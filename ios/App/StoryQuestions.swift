import SwiftUI
import TuiLaoShiCore

/// A told chapter's questions, as the engine's HearChapter(),
/// AnswerChapter() and NextChapterQuestion() report them.
struct Hearing: Decodable, Equatable, Sendable {
    let number: Int
    let title: String
    let text: String
    let question: Int
    let of: Int
    let ask: String
    let choices: [String]
    /// The choice picked, -1 until answered.
    let picked: Int
    /// The right choice once answered, else -1.
    let rightChoice: Int
    let right: Int
    let done: Bool
}

extension Engine {
    func hearChapter(_ id: String) async throws -> Hearing {
        try await decode(Hearing.self) { h, e in h.core.hearChapter(id, error: e) }
    }

    func answerChapter(_ choice: Int) async throws -> Hearing {
        try await decode(Hearing.self) { h, e in h.core.answerChapter(choice, error: e) }
    }

    func nextChapterQuestion() async throws -> Hearing {
        try await decode(Hearing.self) { h, e in h.core.nextChapterQuestion(e) }
    }
}

/// The storyteller's questions on a chapter, as on the Mac: one answer
/// each, the right one shown after. Heard first (听书), the text stays
/// hidden while it is read aloud, and opens once the questions are done;
/// after reading, they check what was read.
struct HearingView: View {
    let item: ReadingItem
    let listenFirst: Bool
    @Environment(Engine.self) private var engine
    @State private var hearing: Hearing?
    @State private var error: String?

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                if let hearing {
                    if listenFirst { listen(hearing) }
                    if hearing.done { done(hearing) } else { question(hearing) }
                } else if let error {
                    Text(error).foregroundStyle(.secondary).accessibilityIdentifier("hearing.trouble")
                } else {
                    ProgressView()
                }
            }
            .padding()
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .navigationTitle(listenFirst ? "听书 Hear it first" : "问 Questions")
        .navigationBarTitleDisplayMode(.inline)
        .task {
            do {
                let h = try await engine.hearChapter(item.id)
                hearing = h
                if listenFirst { Speaker.chinese(h.text) }
            } catch { self.error = error.localizedDescription }
        }
    }

    private func listen(_ h: Hearing) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("第\(h.number)回 \(h.title)").font(Theme.heading(22))
            Text(h.done ? "Heard. The text is open to check." : "The text stays hidden until the questions are done. Listen, then answer from what you heard.")
                .font(.footnote).foregroundStyle(.secondary)
            Button { Speaker.chinese(h.text) } label: { Label("Hear the chapter", systemImage: "speaker.wave.2") }
                .buttonStyle(.bordered)
                .accessibilityIdentifier("hearing.play")
        }
    }

    private func question(_ h: Hearing) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("Question \(h.question) of \(h.of)").font(.caption).foregroundStyle(.secondary)
            ChineseText(text: h.ask, size: 22)
            ForEach(h.choices.indices, id: \.self) { i in
                Button { Task { await answer(i) } } label: {
                    HStack {
                        Text("\(i + 1)").font(.headline.monospacedDigit()).foregroundStyle(.secondary)
                        Text(h.choices[i]).font(.system(size: 20))
                        Spacer()
                        if h.picked >= 0, i == h.rightChoice { Image(systemName: "checkmark.circle.fill").foregroundStyle(Theme.jade) }
                        else if i == h.picked { Image(systemName: "xmark.circle.fill").foregroundStyle(Theme.cinnabar) }
                    }
                    .padding(12)
                    .background(tint(h, i), in: .rect(cornerRadius: 10))
                }
                .buttonStyle(.plain)
                .disabled(h.picked >= 0)
                .accessibilityIdentifier("hearing.choice")
            }
            if h.picked >= 0 {
                Text(h.picked == h.rightChoice ? "对！" : "The answer: \(h.choices[h.rightChoice])")
                    .font(.subheadline).foregroundStyle(h.picked == h.rightChoice ? Theme.jade : Theme.cinnabar)
                Button(h.question < h.of ? "Next question" : "Finish") { Task { await next() } }
                    .buttonStyle(.borderedProminent).tint(Theme.jade)
                    .accessibilityIdentifier("hearing.next")
            }
        }
    }

    private func tint(_ h: Hearing, _ i: Int) -> Color {
        guard h.picked >= 0 else { return Color.secondary.opacity(0.12) }
        if i == h.rightChoice { return Theme.jade.opacity(0.2) }
        if i == h.picked { return Theme.cinnabar.opacity(0.2) }
        return Color.secondary.opacity(0.08)
    }

    @ViewBuilder
    private func done(_ h: Hearing) -> some View {
        Text("\(h.right) of \(h.of) right\(listenFirst ? " from listening" : "").")
            .font(.title3.bold()).foregroundStyle(Theme.jade)
            .accessibilityIdentifier("hearing.score")
        if listenFirst {
            NavigationLink { ReaderView(item: item) } label: {
                Label("Read the text", systemImage: "book").frame(maxWidth: .infinity)
            }
            .buttonStyle(.borderedProminent).tint(Theme.jade)
            .accessibilityIdentifier("hearing.read")
        }
    }

    private func answer(_ i: Int) async {
        do { hearing = try await engine.answerChapter(i) } catch { self.error = error.localizedDescription }
    }

    private func next() async {
        do { hearing = try await engine.nextChapterQuestion() } catch { self.error = error.localizedDescription }
    }
}
