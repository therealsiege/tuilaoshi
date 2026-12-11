import SwiftUI

/// 字炉 The character forge, by the Mac's rules: a character still being
/// learned is shown by its sound and meaning, and its written parts are
/// picked from a tray of look-alikes. A fresh character forged pays like
/// other recall and leaves a material by its radical's element. New
/// characters' parts come from Claude through the game's server; without
/// it, the ones already known are forged and the screen says why.
struct ForgeView: View {
    @Environment(Engine.self) private var engine
    @State private var forge: Forge?
    @State private var note: String?
    @State private var error: String?
    @State private var busy = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                Text("Forge a character you're learning from its written parts.").font(.subheadline).foregroundStyle(.secondary)
                if let forge {
                    if forge.state == "empty" { empty } else { puzzle(forge) }
                    if let error { Text(error).font(.footnote).foregroundStyle(Theme.cinnabar).accessibilityIdentifier("forge.failed") }
                } else if let error {
                    Text(error).foregroundStyle(Theme.cinnabar)
                } else {
                    ProgressView("The forge heats up…")
                }
                if let note {
                    Text(note).font(.footnote).foregroundStyle(Theme.ochre).accessibilityIdentifier("forge.note")
                }
            }
            .padding()
        }
        .navigationTitle("字炉 Character Forge")
        .navigationBarTitleDisplayMode(.inline)
        .task { await start() }
        .onDisappear { Task { try? await engine.endForge(); await engine.refresh() } }
    }

    private func start() async {
        do {
            let f = try await engine.startForge()
            forge = f
            note = f.note
        } catch { self.error = error.localizedDescription }
    }

    private var empty: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text("Nothing to forge").font(.headline)
            Text("No characters under review have known parts yet.").font(.subheadline).foregroundStyle(.secondary)
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("forge.empty")
    }

    @ViewBuilder private func puzzle(_ f: Forge) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text("\(f.n)/\(f.of)").font(.caption.monospacedDigit()).foregroundStyle(.secondary)
            Pinyin.coloured(f.pinyin ?? "").font(.title.weight(.semibold)).accessibilityIdentifier("forge.pinyin")
            Text(f.english ?? "").font(.title3)
        }
        slots(f)
        tray(f)
        if f.state == "struck" { verdict(f) } else {
            HStack {
                Button("Undo") { move(.undo) }.buttonStyle(.bordered).disabled(f.picked.isEmpty || busy)
                    .accessibilityIdentifier("forge.undo")
                Button("Forge 炼") { move(.strike) }.buttonStyle(.borderedProminent).tint(Theme.cinnabar)
                    .disabled(f.picked.isEmpty || busy)
                    .accessibilityIdentifier("forge.strike")
            }
        }
    }

    /// The parts picked, one box per part. Picks past the character's parts
    /// are allowed (striking them cracks), so the row wraps to stay on the
    /// screen (#888); a "+" travels with the box after it.
    private func slots(_ f: Forge) -> some View {
        FlowLayout(spacing: 8, lineSpacing: 6) {
            ForEach(0..<max(f.slots, f.picked.count), id: \.self) { i in
                HStack(spacing: 8) {
                    if i > 0 { Text("+").foregroundStyle(.secondary) }
                    Text(i < f.picked.count ? f.picked[i] : "□")
                        .font(.system(size: 34))
                        .foregroundStyle(i >= f.slots ? Theme.cinnabar : i < f.picked.count ? .primary : .secondary)
                        .frame(minWidth: 48)
                }
            }
            if f.picked.count > f.slots {
                Text("+\(f.picked.count - f.slots) too many").font(.caption).foregroundStyle(Theme.cinnabar)
                    .frame(minHeight: 41)
            }
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(f.picked.joined(separator: "+"))
        .accessibilityIdentifier("forge.slots")
    }

    private func tray(_ f: Forge) -> some View {
        LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 10), count: 4), spacing: 10) {
            ForEach(Array(f.tray.enumerated()), id: \.offset) { i, part in
                Button { move(.pick(i)) } label: {
                    Text(part).font(.system(size: 30)).frame(maxWidth: .infinity, minHeight: 56)
                }
                .buttonStyle(.bordered).tint(Theme.slate)
                .disabled(f.state == "struck" || busy)
                .accessibilityLabel(part)
                .accessibilityIdentifier("forge.tray.\(part)")
            }
        }
    }

    @ViewBuilder private func verdict(_ f: Forge) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(alignment: .firstTextBaseline, spacing: 10) {
                VStack(spacing: 0) {
                    Pinyin.coloured(f.pinyin ?? "").font(.caption)
                    Text(f.chinese ?? "").font(.system(size: 44))
                }
                Text("= " + (f.parts ?? []).joined(separator: " + ")).font(.title2)
            }
            Text(f.right == true ? "Forged!" : "It cracks.")
                .font(.headline).foregroundStyle(f.right == true ? Theme.jade : Theme.cinnabar)
                .accessibilityIdentifier("forge.verdict")
            if let m = f.earned { Text("The forge leaves a \(m.name) \(m.english).").font(.subheadline).foregroundStyle(Theme.jade) }
            if let r = f.radical, !r.isEmpty { Text("Radical \(r)").font(.caption).foregroundStyle(.secondary) }
            Button { move(.next) } label: { Text(f.n < f.of ? "Next character" : "Another round").frame(maxWidth: .infinity, minHeight: 36) }
                .buttonStyle(.borderedProminent).tint(Theme.jade).disabled(busy)
                .accessibilityIdentifier("forge.next")
        }
    }

    private func move(_ m: Engine.ForgeMove) {
        guard !busy else { return }
        busy = true
        Task {
            do {
                let f = try await engine.forge(m)
                forge = f
                error = nil
                if case .next = m { note = f.note }
            } catch { self.error = error.localizedDescription }
            busy = false
        }
    }
}
