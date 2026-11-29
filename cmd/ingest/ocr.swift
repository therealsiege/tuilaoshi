// ocr reads scanned pages with macOS Vision, for cmd/ingest.
//
//	ocr IMAGE...       writes a JSON array, a page an image: the lines
//	                   Vision reads, each with its confidence and box
//	                   (0-1, origin top left)
//	ocr -pinyin        reads Chinese lines on stdin and writes each in
//	                   pinyin with tone marks, a line a line
//
// cmd/ingest compiles it once with swiftc and keeps the binary in its cache.
import AppKit
import Foundation
import Vision

struct Obs: Codable {
    let t: String
    let c: Float
    let x, y, w, h: Double
}

struct Page: Codable {
    let file: String
    let width, height: Int
    let obs: [Obs]
}

func read(_ path: String) -> Page {
    let url = URL(fileURLWithPath: path)
    guard let image = NSImage(contentsOf: url),
          let cg = image.cgImage(forProposedRect: nil, context: nil, hints: nil)
    else {
        FileHandle.standardError.write("ocr: cannot open \(path)\n".data(using: .utf8)!)
        return Page(file: path, width: 0, height: 0, obs: [])
    }
    let req = VNRecognizeTextRequest()
    req.recognitionLevel = .accurate
    req.recognitionLanguages = ["zh-Hans", "en-US"]
    req.usesLanguageCorrection = true
    let handler = VNImageRequestHandler(cgImage: cg, options: [:])
    do {
        try handler.perform([req])
    } catch {
        FileHandle.standardError.write("ocr: \(path): \(error)\n".data(using: .utf8)!)
    }
    var out: [Obs] = []
    for o in req.results ?? [] {
        guard let top = o.topCandidates(1).first else { continue }
        let b = o.boundingBox
        out.append(Obs(t: top.string, c: top.confidence, x: b.minX, y: 1 - b.maxY, w: b.width, h: b.height))
    }
    return Page(file: path, width: cg.width, height: cg.height, obs: out)
}

func pinyin(_ s: String) -> String {
    let m = NSMutableString(string: s)
    CFStringTransform(m, nil, kCFStringTransformMandarinLatin, false)
    return m as String
}

let args = Array(CommandLine.arguments.dropFirst())
if args.first == "-pinyin" {
    while let line = readLine(strippingNewline: true) {
        print(pinyin(line))
    }
    exit(0)
}
var pages: [Page] = []
for path in args {
    autoreleasepool { pages.append(read(path)) }
}
let enc = JSONEncoder()
FileHandle.standardOutput.write(try! enc.encode(pages))
