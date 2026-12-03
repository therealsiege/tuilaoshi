import PencilKit
import SwiftUI
import Vision

/// Reads a character written by hand, on the device: Vision's text
/// recogniser in Simplified Chinese, nothing sent anywhere.
enum Handwriting {
    /// What the image could say, likeliest first: each reading whole, then
    /// its characters one by one, without repeats.
    static func read(_ image: CGImage) async -> [String] {
        await withCheckedContinuation { done in
            let request = VNRecognizeTextRequest { request, _ in
                var out: [String] = []
                for observation in request.results as? [VNRecognizedTextObservation] ?? [] {
                    for candidate in observation.topCandidates(5) {
                        let text = candidate.string.filter { !$0.isWhitespace && !$0.isPunctuation }
                        for reading in [text] + text.map(String.init) where !reading.isEmpty && !out.contains(reading) {
                            out.append(reading)
                        }
                    }
                }
                done.resume(returning: out)
            }
            request.recognitionLevel = .accurate
            request.recognitionLanguages = ["zh-Hans"]
            request.usesLanguageCorrection = false
            do {
                try VNImageRequestHandler(cgImage: image).perform([request])
            } catch {
                done.resume(returning: [])
            }
        }
    }

    /// A drawing as black strokes on white, with a margin, as the
    /// recogniser reads best.
    static func image(of drawing: PKDrawing) -> CGImage? {
        let bounds = drawing.bounds.insetBy(dx: -24, dy: -24)
        guard !drawing.strokes.isEmpty, bounds.width > 0, bounds.height > 0 else { return nil }
        let format = UIGraphicsImageRendererFormat()
        format.scale = 2
        let image = UIGraphicsImageRenderer(size: bounds.size, format: format).image { ctx in
            UIColor.white.setFill()
            ctx.fill(CGRect(origin: .zero, size: bounds.size))
            let light = UITraitCollection(userInterfaceStyle: .light)
            light.performAsCurrent {
                drawing.image(from: bounds, scale: 2).draw(in: CGRect(origin: .zero, size: bounds.size))
            }
        }
        return image.cgImage
    }
}

/// A square to write a character in, with a finger or Pencil.
struct HandwritingPad: UIViewRepresentable {
    @Binding var drawing: PKDrawing

    func makeUIView(context: Context) -> PKCanvasView {
        let canvas = PKCanvasView()
        canvas.drawingPolicy = .anyInput
        canvas.tool = PKInkingTool(.pen, color: .black, width: 12)
        canvas.backgroundColor = .white
        canvas.overrideUserInterfaceStyle = .light
        canvas.delegate = context.coordinator
        canvas.accessibilityIdentifier = "battle.pad"
        return canvas
    }

    func updateUIView(_ canvas: PKCanvasView, context: Context) {
        if canvas.drawing != drawing { canvas.drawing = drawing }
    }

    func makeCoordinator() -> Coordinator { Coordinator(drawing: $drawing) }

    final class Coordinator: NSObject, PKCanvasViewDelegate {
        let drawing: Binding<PKDrawing>
        init(drawing: Binding<PKDrawing>) { self.drawing = drawing }
        func canvasViewDrawingDidChange(_ canvas: PKCanvasView) { drawing.wrappedValue = canvas.drawing }
    }
}
