import Vision
import XCTest

extension XCUIElement {
    /// Why the element is cut off on screen, or nil when it shows whole.
    ///
    /// `isHittable` only asks whether the element's centre takes a tap: it
    /// passes a button whose label reads "A…", or one hanging off a sheet or
    /// the screen. So this checks the frame lies inside the window, then
    /// reads the pixels in it: the text recognised there must spell the
    /// whole label, with no "…".
    @MainActor
    func cutOff(in app: XCUIApplication) -> String? {
        let f = frame
        let window = app.windows.firstMatch.frame
        guard !f.isEmpty else { return "\(label): has no frame" }
        guard window.contains(f) else { return "\(label): \(f) runs past the window \(window)" }
        let shot = app.screenshot().image
        let s = shot.scale
        let crop = CGRect(x: f.minX * s, y: f.minY * s, width: f.width * s, height: f.height * s).integral
        guard let piece = shot.cgImage?.cropping(to: crop) else { return "\(label): can't crop the screenshot to \(f)" }
        let read = Self.text(in: piece)
        if read.contains("…") || read.contains("...") || !Self.squash(read).contains(Self.squash(label)) {
            return "\(label): reads \"\(read)\" on screen"
        }
        return nil
    }

    /// The text recognised in image, top line first.
    private static func text(in image: CGImage) -> String {
        let request = VNRecognizeTextRequest()
        request.recognitionLevel = .accurate
        request.usesLanguageCorrection = false
        request.recognitionLanguages = ["zh-Hans", "en-US"]
        try? VNImageRequestHandler(cgImage: image).perform([request])
        return (request.results ?? [])
            .sorted { $0.boundingBox.minY > $1.boundingBox.minY } // Vision's origin is bottom left
            .compactMap { $0.topCandidates(1).first?.string }
            .joined(separator: " ")
    }

    /// Lowercased, without spaces, so a label wrapped onto two lines still matches.
    private static func squash(_ s: String) -> String {
        s.lowercased().filter { !$0.isWhitespace }
    }
}
