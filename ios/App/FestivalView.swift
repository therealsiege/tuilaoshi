import SwiftUI

/// The festivals quiz, as the engine's Festival() reports it (mobile/festival.go).
struct FestivalScreen: Decodable, Equatable, Sendable {
    struct Line: Decodable, Equatable, Sendable { let text: String; let pinyin: String? }
    struct Word: Decodable, Equatable, Sendable { let chinese: String; let pinyin: String; let meaning: String }
    struct Question: Decodable, Equatable, Sendable { let text: String; let pinyin: String?; let state: String } // open, done or locked
    struct Asking: Decodable, Equatable, Sendable {
        let n: Int
        let question: Line
        let choices: [Line]
        let answered: Int // the choice taken, or -1
        let right: Int    // the right choice once answered, else -1
    }
    let ok: Bool
    let name: String?
    let pinyin: String?
    let english: String?
    let date: String?
    let days: Int
    let on: Bool
    let desc: String?
    let text: String?
    let textEnglish: String?
    let words: [Word]
    let questions: [Question]
    let added: Int
    let questionPay: Int
    let festivalPay: Int
    let ingots: Int
    let claimed: Bool
    let asking: Asking?
    let note: String?
    let paid: Bool?
}

extension Engine {
    func festival() async throws -> FestivalScreen { try await decode(FestivalScreen.self) { h, e in h.core.festival(e) } }
    func festivalAsk(_ n: Int) async throws -> FestivalScreen { try await decode(FestivalScreen.self) { h, e in h.core.festivalAsk(n, error: e) } }
    func festivalAnswer(_ i: Int) async throws -> FestivalScreen { try await decode(FestivalScreen.self) { h, e in h.core.festivalAnswer(i, error: e) } }
}

/// 节日: the Chinese festival on now, or the next with a countdown, by the
/// Mac's rules. While one is on its story is read, its words join the
/// reviews, and its two questions pay: a miss shuts one until tomorrow,
/// and both right pay a 元宝.
struct FestivalView: View {
    @Environment(Engine.self) private var engine
    @State private var f: FestivalScreen?
    @State private var english = false
    @State private var failed: String?

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                if let f {
                    if !f.ok {
                        Text("No festival dates ahead: the calendar needs extending.").foregroundStyle(.secondary)
                    } else if let a = f.asking {
                        question(a, f)
                    } else if f.on {
                        today(f)
                    } else {
                        ahead(f)
                    }
                } else if let failed {
                    Text(failed).foregroundStyle(Theme.cinnabar)
                } else {
                    ProgressView()
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding()
        }
        .navigationTitle("节日 Festivals")
        .navigationBarTitleDisplayMode(.inline)
        .task { await load { try await engine.festival() } }
    }

    private func heading(_ f: FestivalScreen) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            if let p = f.pinyin { Pinyin.coloured(p).font(.subheadline) }
            Text(f.on ? "\(f.name ?? "")快乐！" : f.name ?? "").font(Theme.heading(34)).accessibilityIdentifier("festival.name")
            Text(f.english ?? "").font(.headline)
            Text(f.on ? "Today" : "\(f.date ?? "") · in \(f.days) day\(f.days == 1 ? "" : "s")")
                .font(.subheadline).foregroundStyle(f.on ? Theme.jade : .secondary)
        }
    }

    @ViewBuilder private func ahead(_ f: FestivalScreen) -> some View {
        heading(f)
        if let d = f.desc { Text(d).font(.body) }
        words(f)
        Text("When it comes, its story, two questions and a 元宝 will be here, and its words join your reviews.")
            .font(.footnote).foregroundStyle(.secondary)
    }

    @ViewBuilder private func today(_ f: FestivalScreen) -> some View {
        heading(f)
        if f.added > 0 {
            Text("\(f.added) festival words joined your reviews.").font(.footnote).foregroundStyle(Theme.jade)
        }
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                Text("故事 The story").font(Theme.heading(20))
                Spacer()
                Button { Speaker.chinese(f.text ?? "") } label: { Image(systemName: "speaker.wave.2") }
                    .accessibilityLabel("Read the story aloud")
            }
            ChineseText(text: f.text ?? "", size: 20).accessibilityIdentifier("festival.story")
            Toggle("English", isOn: $english).font(.subheadline).accessibilityIdentifier("festival.english")
            if english, let en = f.textEnglish { Text(en).font(.callout).foregroundStyle(.secondary) }
        }
        VStack(alignment: .leading, spacing: 8) {
            Text("问题 Questions").font(Theme.heading(20))
            Text("\(f.questionPay) 铜钱 each; both: +\(f.festivalPay) 铜钱 +\(f.ingots) 元宝").font(.caption).foregroundStyle(.secondary)
            ForEach(Array(f.questions.enumerated()), id: \.offset) { i, q in
                Button { Task { await load { try await engine.festivalAsk(i) } } } label: {
                    HStack(alignment: .firstTextBaseline) {
                        Glossed(chinese: q.text, pinyin: q.pinyin, size: 18)
                        Spacer()
                        switch q.state {
                        case "done": Image(systemName: "checkmark.circle.fill").foregroundStyle(Theme.jade)
                        case "locked": Text("tomorrow").font(.caption).foregroundStyle(.secondary)
                        default: Image(systemName: "chevron.right").foregroundStyle(.secondary)
                        }
                    }
                    .padding(12)
                    .background(.background.secondary, in: .rect(cornerRadius: 12))
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("festival.question.\(i)")
            }
            if f.claimed { Label("The festival's reward is yours.", systemImage: "seal.fill").font(.footnote).foregroundStyle(Theme.ochre) }
        }
        words(f)
        note(f)
    }

    @ViewBuilder private func question(_ a: FestivalScreen.Asking, _ f: FestivalScreen) -> some View {
        Text(f.text ?? "").font(.callout).foregroundStyle(.secondary)
        Glossed(chinese: a.question.text, pinyin: a.question.pinyin, size: 24)
        ForEach(Array(a.choices.enumerated()), id: \.offset) { i, c in
            Button { Task { await load { try await engine.festivalAnswer(i) } } } label: {
                HStack {
                    Glossed(chinese: c.text, pinyin: c.pinyin, size: 20)
                    Spacer()
                    if a.answered >= 0, i == a.right { Image(systemName: "checkmark.circle.fill").foregroundStyle(Theme.jade) }
                    if a.answered == i, i != a.right { Image(systemName: "xmark.circle.fill").foregroundStyle(Theme.cinnabar) }
                }
                .padding(12)
                .background(tint(a, i).opacity(0.15), in: .rect(cornerRadius: 12))
            }
            .buttonStyle(.plain)
            .disabled(a.answered >= 0)
            .accessibilityIdentifier("festival.choice.\(i)")
        }
        note(f)
        if a.answered >= 0 {
            Button("Back to the festival") { Task { await load { try await engine.festival() } } }
                .buttonStyle(.borderedProminent).tint(Theme.jade)
                .accessibilityIdentifier("festival.back")
        }
    }

    private func tint(_ a: FestivalScreen.Asking, _ i: Int) -> Color {
        guard a.answered >= 0 else { return Theme.slate }
        return i == a.right ? Theme.jade : i == a.answered ? Theme.cinnabar : .clear
    }

    @ViewBuilder private func words(_ f: FestivalScreen) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("词语 Its words").font(Theme.heading(20))
            FlowLayout(spacing: 14, lineSpacing: 10) {
                ForEach(f.words, id: \.chinese) { w in Glossed(chinese: w.chinese, pinyin: w.pinyin, english: w.meaning) }
            }
        }
    }

    @ViewBuilder private func note(_ f: FestivalScreen) -> some View {
        if let n = f.note {
            Text(n).font(.callout).foregroundStyle(f.paid == true ? Theme.jade : Theme.ochre).accessibilityIdentifier("festival.note")
        }
    }

    private func load(_ get: () async throws -> FestivalScreen) async {
        do {
            let next = try await get()
            if let a = next.asking, a.answered >= 0, f?.asking?.answered ?? -1 < 0 {
                (next.paid == true ? Cue.coins : Cue.wrong).play()
            }
            f = next
            failed = nil
        } catch {
            failed = "Couldn't open the festival: \(error.localizedDescription)"
        }
    }
}
