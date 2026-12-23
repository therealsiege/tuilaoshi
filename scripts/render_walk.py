"""Render a rigged, animated GLB as walk-cycle sprite frames.

Run headless (Blender 5.3; --factory-startup keeps add-ons out):
  blender -b --factory-startup -P scripts/render_walk.py -- --glb IN.glb --out DIR \
      [--frames 8] [--size 192] [--start F --period N] [--staff RightHand]

The road map's 唐僧 (ios/App/Assets.xcassets/Pilgrim.spriteatlas) came from a
Higgsfield Meshy 7 model of his approved sheet with the Casual_Walk action:
  --start 37 --period 33 --frames 8 --size 192 --staff RightHand --staff-ahead 0.2
then each DIR/<dir>_<n>.png copied in as pilgrim-<dir>-<n>.

Writes DIR/<dir>_<n>.png for dir in down, up, left, right: an orthographic
camera looking down at 30 degrees, transparent background, flat-lit colour
with an ink outline (Freestyle). The walk is held in place: the hips are kept
over the origin on every frame.
"""
import argparse
import math
import os
import sys

import bpy
from mathutils import Vector

argv = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
ap = argparse.ArgumentParser()
ap.add_argument("--glb", required=True)
ap.add_argument("--out", required=True)
ap.add_argument("--frames", type=int, default=8)
ap.add_argument("--size", type=int, default=256)
ap.add_argument("--elev", type=float, default=30.0)
ap.add_argument("--start", type=int, default=0, help="first frame of one stride (0: the action start)")
ap.add_argument("--period", type=int, default=0, help="frames in one stride (0: the whole action)")
ap.add_argument("--hide", default="Icosphere", help="comma-separated mesh names left out")
ap.add_argument("--staff", default="", help="bone the nine-ringed staff follows (e.g. RightHand); empty: no staff")
ap.add_argument("--staff-ahead", type=float, default=0.14, help="metres the staff stands ahead of the hand")
ap.add_argument("--staff-height", type=float, default=1.07, help="staff height as a share of the figure's")
args = ap.parse_args(argv)
os.makedirs(args.out, exist_ok=True)

# Empty scene.
bpy.ops.wm.read_factory_settings(use_empty=True)
scene = bpy.context.scene
bpy.ops.import_scene.gltf(filepath=args.glb)

arm = next((o for o in scene.objects if o.type == "ARMATURE"), None)
hidden = set(filter(None, args.hide.split(",")))
for o in scene.objects:
    if o.type == "MESH" and o.name in hidden:
        o.hide_render = True
meshes = [o for o in scene.objects if o.type == "MESH" and o.name not in hidden]
if not meshes:
    sys.exit("no mesh in " + args.glb)



def emission_mat(name, rgb):
    mat = bpy.data.materials.new(name)
    mat.use_nodes = True
    nt = mat.node_tree
    nt.nodes.clear()
    out = nt.nodes.new("ShaderNodeOutputMaterial")
    em = nt.nodes.new("ShaderNodeEmission")
    em.inputs["Color"].default_value = (*rgb, 1)
    nt.links.new(em.outputs["Emission"], out.inputs["Surface"])
    return mat


def add_part(obj_op, mat, parent, **kw):
    obj_op(**kw)
    o = bpy.context.active_object
    o.data.materials.append(mat)
    o.parent = parent
    return o


def build_staff(height):
    """The nine-ringed staff (锡杖): a wooden shaft with a pewter head, a
    gourd-shaped loop and rings hanging on it. Built around its own origin at
    the foot, standing on +Z, the loop in the XZ plane (facing the camera)."""
    root = bpy.data.objects.new("STAFF", None)
    scene.collection.objects.link(root)
    wood = emission_mat("staff_wood", (0.32, 0.22, 0.13))
    pewter = emission_mat("staff_pewter", (0.62, 0.63, 0.64))
    m = bpy.ops.mesh
    head = height * 0.16                 # the loop's height
    shaft = height - head
    r = max(0.014, height * 0.009)
    add_part(m.primitive_cylinder_add, wood, root, radius=r, depth=shaft * 0.86,
             location=(0, 0, shaft * 0.43), vertices=10)
    add_part(m.primitive_cylinder_add, pewter, root, radius=r * 1.05, depth=shaft * 0.14,
             location=(0, 0, shaft * 0.93), vertices=10)
    add_part(m.primitive_cylinder_add, pewter, root, radius=r * 1.2, depth=0.05,
             location=(0, 0, 0.025), vertices=10)
    # Gourd loop: a wide lower ring and a narrower upper one, in the XZ plane.
    lo_r, hi_r = head * 0.36, head * 0.24
    ring = dict(major_segments=32, minor_segments=6, rotation=(math.pi / 2, 0, 0))
    add_part(m.primitive_torus_add, pewter, root, major_radius=lo_r, minor_radius=r * 0.55,
             location=(0, 0, shaft + lo_r * 0.9), **ring)
    add_part(m.primitive_torus_add, pewter, root, major_radius=hi_r, minor_radius=r * 0.55,
             location=(0, 0, shaft + lo_r * 1.7 + hi_r * 0.6), **ring)
    add_part(m.primitive_cone_add, pewter, root, radius1=r * 1.6, radius2=0, depth=head * 0.22,
             location=(0, 0, height - head * 0.05), vertices=10)
    add_part(m.primitive_cylinder_add, pewter, root, radius=r * 0.8, depth=lo_r * 1.9,
             location=(0, 0, shaft + lo_r * 0.95), vertices=8)
    # Rings hanging on the lower loop, three a side.
    rr = head * 0.13
    for side in (-1, 1):
        for k in range(3):
            a = math.radians(200 + 25 * k) if side < 0 else math.radians(-20 - 25 * k)
            x = lo_r * math.cos(a) * 1.0
            z = shaft + lo_r * 0.9 + lo_r * math.sin(a) - rr * 0.8
            add_part(m.primitive_torus_add, pewter, root, major_radius=rr, minor_radius=r * 0.4,
                     location=(x, 0, z), major_segments=20, minor_segments=5,
                     rotation=(math.pi / 2, 0, side * 0.35 * (k + 1)))
    return root

# Root everything under one pivot we can turn per direction.
pivot = bpy.data.objects.new("PIVOT", None)
scene.collection.objects.link(pivot)
for o in scene.objects:
    if o.parent is None and o is not pivot:
        o.parent = pivot

staff_root = None
fig_lo = 0.0
if args.staff:
    if not arm or args.staff not in arm.pose.bones:
        sys.exit(f"no bone {args.staff!r}; bones: {[b.name for b in arm.pose.bones] if arm else []}")
    deps = bpy.context.evaluated_depsgraph_get()
    zs = []
    for m_ in meshes:
        ev = m_.evaluated_get(deps)
        zs += [(ev.matrix_world @ v.co).z for v in ev.to_mesh().vertices]
        ev.to_mesh_clear()
    fig_lo, fig_hi = min(zs), max(zs)
    staff_root = build_staff((fig_hi - fig_lo) * args.staff_height)
    meshes += [o for o in staff_root.children if o.type == "MESH"]


def place_staff(foot_z, yaw):
    """Stand the staff upright under the hand (call after frame_set)."""
    if not staff_root:
        return
    bpy.context.view_layer.update()
    pb = arm.pose.bones[args.staff]
    hand = arm.matrix_world @ pb.head
    # A little ahead of the hand, in the walking direction (the model faces
    # -Y before the turn), so it never crosses the face in the side views.
    fwd = Vector((math.sin(yaw), -math.cos(yaw), 0)) * args.staff_ahead
    staff_root.location = (hand.x + fwd.x, hand.y + fwd.y, foot_z)
    # The loop always faces the camera: the staff's one shape that reads.
    staff_root.rotation_euler = (0, 0, 0)

# The walk action's range.
start, end = 1, 1
if arm and arm.animation_data and arm.animation_data.action:
    start, end = (int(round(v)) for v in arm.animation_data.action.frame_range)
elif arm and arm.animation_data is None:
    pass
if args.start:
    start = args.start
cycle = args.period or max(1, end - start)
samples = [start + round(i * cycle / args.frames) for i in range(args.frames)]


def hips_bone():
    if not arm:
        return None
    for name in ("Hips", "hips", "mixamorig:Hips", "pelvis", "Pelvis", "root"):
        if name in arm.pose.bones:
            return arm.pose.bones[name]
    return next((b for b in arm.pose.bones if b.parent is None), None)


hips = hips_bone()


def world_bounds():
    deps = bpy.context.evaluated_depsgraph_get()
    lo = Vector((1e9, 1e9, 1e9))
    hi = Vector((-1e9, -1e9, -1e9))
    for m in meshes:
        ev = m.evaluated_get(deps)
        for v in ev.to_mesh().vertices:
            w = ev.matrix_world @ v.co
            lo = Vector(map(min, lo, w))
            hi = Vector(map(max, hi, w))
        ev.to_mesh_clear()
    return lo, hi


# Hold the walk in place: per sampled frame, shift the pivot so the hips sit
# over the origin (x, y); the feet go on z = 0 from the first frame's bounds.
offsets = {}
for f in samples:
    pivot.location = (0, 0, 0)
    scene.frame_set(f)
    if hips:
        h = arm.matrix_world @ hips.head
        offsets[f] = Vector((-h.x, -h.y, 0))
    else:
        offsets[f] = Vector((0, 0, 0))

pivot.location = offsets[samples[0]]
scene.frame_set(samples[0])
place_staff(fig_lo + 0.01 if staff_root else 0, 0)
lo, hi = world_bounds()
height = hi.z - lo.z
ground = lo.z

# Flat, bright colour: no scene lights, the base colour shown as it is.
for m in meshes:
    for slot in m.material_slots:
        mat = slot.material
        if not mat or not mat.use_nodes:
            continue
        nt = mat.node_tree
        bsdf = next((n for n in nt.nodes if n.type == "BSDF_PRINCIPLED"), None)
        out = next((n for n in nt.nodes if n.type == "OUTPUT_MATERIAL"), None)
        if not bsdf or not out:
            continue
        col = bsdf.inputs["Base Color"]
        emit = nt.nodes.new("ShaderNodeEmission")
        if col.is_linked:
            nt.links.new(col.links[0].from_socket, emit.inputs["Color"])
        else:
            emit.inputs["Color"].default_value = col.default_value
        nt.links.new(emit.outputs["Emission"], out.inputs["Surface"])

world = bpy.data.worlds.new("W")
world.color = (0, 0, 0)
scene.world = world

cam_data = bpy.data.cameras.new("CAM")
cam_data.type = "ORTHO"
cam_data.ortho_scale = height * 1.15
cam = bpy.data.objects.new("CAM", cam_data)
scene.collection.objects.link(cam)
scene.camera = cam
elev = math.radians(args.elev)
dist = 10.0
mid_z = ground + height / 2
cam.location = (0, -dist * math.cos(elev), mid_z + dist * math.sin(elev))
cam.rotation_euler = (math.pi / 2 - elev, 0, 0)

r = scene.render
r.engine = "BLENDER_EEVEE"
r.resolution_x = r.resolution_y = args.size
r.film_transparent = True
r.image_settings.file_format = "PNG"
r.image_settings.color_mode = "RGBA"
scene.view_settings.view_transform = "Standard"
r.use_freestyle = True
r.line_thickness_mode = "ABSOLUTE"
r.line_thickness = max(0.8, args.size / 300)
ls = scene.view_layers[0].freestyle_settings.linesets
lineset = ls[0] if len(ls) else ls.new("ink")
if lineset.linestyle is None:
    lineset.linestyle = bpy.data.linestyles.new("ink")
lineset.linestyle.color = (0.06, 0.045, 0.04)
lineset.select_by_visibility = True
lineset.select_silhouette = True
lineset.select_border = True
lineset.select_crease = False

# The model faces -Y (toward the camera) in glTF's import; "down" walks
# toward the viewer.
turns = {"down": 0.0, "left": -math.pi / 2, "up": math.pi, "right": math.pi / 2}
for name, yaw in turns.items():
    pivot.rotation_euler = (0, 0, yaw)
    for i, f in enumerate(samples):
        off = offsets[f]
        c, s = math.cos(yaw), math.sin(yaw)
        pivot.location = (c * off.x - s * off.y, s * off.x + c * off.y, -ground)
        scene.frame_set(f)
        place_staff(0.01, yaw)
        r.filepath = os.path.join(args.out, f"{name}_{i}.png")
        bpy.ops.render.render(write_still=True)
print(f"rendered {len(turns) * len(samples)} frames, cycle {start}-{end}, height {height:.2f}")
