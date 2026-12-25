import SwiftUI

/// The chapter the journey stands at, as the engine's Chapter() reports
/// it: the scene that opens it, the words being learned, and the line of
/// the record waiting to be written.
struct Chapter: Decodable, Equatable, Sendable {
    struct Words: Decodable, Equatable, Sendable {
        let chapter: Int
        let learned: Int
        let needed: Int // how many learned open the next chapter
        let total: Int
    }

    let number: Int
    let title: String
    let opening: String?
    let scene: String? // the reading that opens it, once the chapter is open
    let unread: Bool?
    let words: Words?
    let line: RecordLine?

    /// The scene still to read before the chapter's battle.
    var toRead: ReadingItem? {
        guard unread == true, let scene else { return nil }
        return ReadingItem(id: scene, title: title, tag: "chapter")
    }
}

/// A chapter's line of the scribe's record, laid from word tiles.
struct RecordLine: Decodable, Equatable, Sendable {
    let chapter: Int
    let english: String
    let tiles: [RoadGate.Tile]
    let built: String
    let note: String?
    let laid: String?
    let written: Bool?
}

extension Engine {
    /// The chapter the journey stands at; nil once the last is won.
    func chapter() async throws -> Chapter? { try await decode(Chapter?.self) { h, e in h.core.chapter(e) } }

    /// Records a chapter's scene as read.
    func markChapterRead(_ n: Int) async throws { try await call { try $0.core.markChapterRead(n) } }

    /// Lays a tile of the record's line, by its position as shown, or takes the last back (nil).
    func layLine(_ tile: Int?) async throws -> RecordLine {
        try await decode(RecordLine.self) { h, e in
            if let tile { h.core.layLine(tile, error: e) } else { h.core.undoLine(e) }
        }
    }
}

/// On the road, where no banner shows: the chapter, how many of its words
/// are learned, and its scene to read or its line to write.
struct ChapterStrip: View {
    let chapter: Chapter
    let read: () -> Void
    let write: (RecordLine) -> Void

    var body: some View {
        HStack(spacing: 10) {
            VStack(alignment: .leading, spacing: 2) {
                Text(chapter.line.map { "Chapter \($0.chapter) is won" } ?? chapter.title).font(.subheadline.bold())
                if let w = chapter.words {
                    Text(progress(w)).font(.caption).foregroundStyle(.secondary)
                        .accessibilityIdentifier("chapter.words")
                }
            }
            Spacer(minLength: 0)
            Group {
                if let line = chapter.line {
                    Button("Write") { write(line) }
                        .accessibilityLabel("Write its line of the record")
                        .accessibilityIdentifier("chapter.write")
                } else if chapter.toRead != nil {
                    Button("Read") { read() }
                        .accessibilityLabel("Read the chapter")
                        .accessibilityIdentifier("chapter.read")
                }
            }
            .fixedSize() // the words beside it wrap instead
        }
        .buttonStyle(.borderedProminent).tint(Theme.jade)
        .padding(12)
        .background(.thinMaterial, in: .rect(cornerRadius: 12))
        .padding(.horizontal)
    }

    private func progress(_ w: Chapter.Words) -> String {
        let count = "\(w.learned) of chapter \(w.chapter)'s \(w.total) words learned"
        return w.learned < w.needed ? "\(count). \(w.needed) open chapter \(w.chapter + 1)." : "\(count)."
    }
}

/// A chapter's scene, read word by word before its battle.
struct ChapterSheet: View {
    let chapter: Chapter
    let item: ReadingItem
    let fight: Bool // the battle comes next
    let done: () -> Void // the scene is read
    @Environment(Engine.self) private var engine
    @Environment(\.dismiss) private var dismiss
    @State private var error: String?

    var body: some View {
        NavigationStack {
            ReaderView(item: item, intro: [chapter.opening, "Tap any word for its pinyin and meaning."].compactMap(\.self).joined(separator: "\n\n"))
                .lookupDestinations()
                .toolbar {
                    ToolbarItem(placement: .topBarLeading) {
                        Button("Close") { dismiss() }.accessibilityIdentifier("chapter.close")
                    }
                }
                .safeAreaInset(edge: .bottom) {
                    VStack(spacing: 6) {
                        if let error { Text(error).font(.footnote).foregroundStyle(Theme.cinnabar) }
                        Button { Task { await finish() } } label: {
                            Text(fight ? "On to the battle" : "I've read it").frame(maxWidth: .infinity)
                        }
                        .buttonStyle(.borderedProminent).tint(fight ? Theme.cinnabar : Theme.jade)
                        .accessibilityIdentifier("chapter.done")
                    }
                    .padding()
                    .background(.bar)
                }
        }
    }

    private func finish() async {
        do {
            try await engine.markChapterRead(chapter.number)
            done()
        } catch { self.error = error.localizedDescription }
    }
}

/// The scribe's line, written once a chapter is won: its words laid in order.
struct RecordSheet: View {
    @State var line: RecordLine
    let close: () -> Void
    @Environment(Engine.self) private var engine
    @State private var error: String?

    var body: some View {
        SheetFrame(title: "西游记 The record") {
            Text("Chapter \(line.chapter) is won. You keep the pilgrims' record: write its line.").font(.subheadline)
            Text(line.english).font(.headline)
            Text(line.built.isEmpty ? "…" : line.built + (line.written == true ? "。" : ""))
                .font(.title.weight(.semibold)) // grows with the text size
                .foregroundStyle(line.built.isEmpty ? .secondary : .primary)
                .frame(maxWidth: .infinity, minHeight: 52, alignment: .leading)
                .padding(.horizontal, 10)
                .background(Theme.ochre.opacity(0.12), in: .rect(cornerRadius: 10))
                .accessibilityIdentifier("record.built")
            if line.written == true {
                Label("It is written. Read it again with the chapter in 读 Read.", systemImage: "checkmark.seal").foregroundStyle(Theme.jade)
                Button { close() } label: { Text("Walk on").frame(maxWidth: .infinity) }
                    .buttonStyle(.borderedProminent).tint(Theme.jade)
                    .accessibilityIdentifier("record.done")
            } else {
                // Over the tiles, where a wrong order is seen at any text size.
                if let n = line.note, !n.isEmpty {
                    Text(n).font(.subheadline).foregroundStyle(Theme.cinnabar).accessibilityIdentifier("record.note")
                }
                tiles
                HStack {
                    Button("Undo") { Task { await place(nil) } }.disabled(line.built.isEmpty)
                        .accessibilityIdentifier("record.undo")
                    Spacer()
                    Button("Write it later", role: .cancel, action: close).accessibilityIdentifier("record.later")
                }
            }
            if let error { Text(error).foregroundStyle(Theme.cinnabar) }
        }
        .accessibilityIdentifier("record")
    }

    private var tiles: some View {
        FlowLayout(spacing: 8, lineSpacing: 8) {
            ForEach(Array(line.tiles.enumerated()), id: \.offset) { i, t in
                Button { Task { await place(i) } } label: { Text(t.word).font(.title3) }
                    .buttonStyle(.bordered)
                    .tint(t.laid == true ? Theme.slate : Theme.ochre)
                    .disabled(t.laid == true)
                    .accessibilityIdentifier("record.tile.\(i)")
            }
        }
    }

    private func place(_ i: Int?) async {
        do {
            line = try await engine.layLine(i)
            error = nil
            if line.written == true {
                Cue.right.play()
                Speaker.chinese(line.built)
            } else if line.laid == "wrong" { Cue.wrong.play() }
        } catch { self.error = error.localizedDescription }
    }
}
