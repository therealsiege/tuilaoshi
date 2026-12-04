import SwiftUI

/// Talking with Claude, reached from camp: the tutor's chat and sparring
/// with the party (成语接龙), with the Mac's prompts and rules.
struct TalkView: View {
    var body: some View {
        List {
            NavigationLink { ChatView() } label: {
                TalkRow(chinese: "对话", pinyin: "duì huà", english: "Chat with the tutor",
                        detail: "Write in Chinese or English; the tutor answers, corrects and reads aloud")
            }
            .accessibilityIdentifier("talk.chat")
            NavigationLink { SparView() } label: {
                TalkRow(chinese: "成语接龙", pinyin: "chéng yǔ jiē lóng", english: "Spar: the idiom chain",
                        detail: "Duel a companion: each idiom starts where the last one ended")
            }
            .accessibilityIdentifier("talk.spar")
        }
        .navigationTitle("谈 Talk")
    }
}

private struct TalkRow: View {
    let chinese: String
    let pinyin: String
    let english: String
    let detail: String

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            Ruby(chinese: chinese, pinyin: pinyin, size: 22)
            Text(english).font(.headline)
            Text(detail).font(.caption).foregroundStyle(.secondary)
        }
        .padding(.vertical, 4)
    }
}

/// Chinese with its pinyin over it, a syllable over each character when
/// they match, else the whole reading over the whole.
struct Ruby: View {
    let chinese: String
    let pinyin: String
    var size: CGFloat = 24

    var body: some View {
        let chars = chinese.map(String.init)
        var syllables = pinyin.split(separator: " ").map(String.init)
        if chars.filter(Self.isHan).count == syllables.count {
            let readings = chars.map { Self.isHan($0) ? syllables.removeFirst() : " " }
            HStack(alignment: .bottom, spacing: 2) {
                ForEach(chars.indices, id: \.self) { i in cell(chars[i], readings[i]) }
            }
        } else {
            cell(chinese, pinyin)
        }
    }

    static func isHan(_ s: String) -> Bool {
        s.unicodeScalars.allSatisfy { (0x3400...0x9FFF).contains($0.value) }
    }

    private func cell(_ text: String, _ reading: String) -> some View {
        VStack(spacing: 0) {
            Pinyin.coloured(reading).font(.system(size: size * 0.45))
            Text(text).font(.system(size: size))
        }
        .fixedSize()
    }
}

/// A line split into words, each word's pinyin over it and, when glosses
/// are on, its English under it.
struct GlossedLine: View {
    let line: Reading.Line
    var english = true

    var body: some View {
        FlowLayout(spacing: 2, lineSpacing: 8) {
            ForEach(Array(line.tokens.enumerated()), id: \.offset) { _, tok in
                if tok.word {
                    VStack(spacing: 0) {
                        Pinyin.coloured(tok.pinyin ?? " ").font(.caption2)
                        Text(tok.text).font(.title3)
                        if english, let en = tok.english, !en.isEmpty {
                            Text(en).font(.system(size: 9)).foregroundStyle(.secondary).lineLimit(1).frame(maxWidth: 90)
                        }
                    }
                    .fixedSize(horizontal: false, vertical: true)
                } else {
                    Text(tok.text).font(.body)
                }
            }
        }
    }
}

/// The tutor chat (对话), as on the Mac: the whole conversation goes to the
/// tutor each time, and the Chinese of each answer is read aloud when
/// voices are on.
struct ChatView: View {
    @Environment(Engine.self) private var engine
    @Environment(Account.self) private var account
    @State private var messages: [Message] = []
    @State private var draft = ""
    @State private var waiting = false
    @State private var note: String?
    @State private var glosses = true

    struct Message: Identifiable {
        let id = UUID()
        let turn: ChatTurn
        var lines: [Reading.Line]? = nil
        var spoken = ""
    }

    var body: some View {
        VStack(spacing: 0) {
            ScrollViewReader { proxy in
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 14) {
                        intro
                        ForEach(messages) { bubble($0).id($0.id) }
                        if waiting {
                            Text("老师在想… The tutor is thinking").font(.footnote).foregroundStyle(.secondary)
                        }
                        if let note {
                            Text(note).font(.footnote).foregroundStyle(Theme.cinnabar).accessibilityIdentifier("chat.note")
                        }
                    }
                    .padding()
                }
                .onChange(of: messages.count) { if let last = messages.last { withAnimation { proxy.scrollTo(last.id, anchor: .bottom) } } }
            }
            compose
        }
        .navigationTitle("对话 Chat")
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Toggle("English", isOn: $glosses).toggleStyle(.button)
                    .accessibilityLabel("English under the words")
            }
        }
    }

    @ViewBuilder
    private var intro: some View {
        if account.claude == nil {
            Text(ClaudeTrouble.signedOut("Chat with the tutor"))
                .font(.callout).foregroundStyle(.secondary)
                .accessibilityIdentifier("chat.trouble")
        } else if messages.isEmpty {
            VStack(alignment: .leading, spacing: 6) {
                HStack(alignment: .bottom, spacing: 8) {
                    Ruby(chinese: "你好！", pinyin: "nǐ hǎo", size: 22)
                    Ruby(chinese: "我们聊聊吧。", pinyin: "wǒ men liáo liao ba", size: 22)
                }
                Text("Hello! Let's talk. Write in Chinese or English; the tutor answers in both, at your level.")
                    .font(.callout).foregroundStyle(.secondary)
            }
        }
    }

    private func bubble(_ m: Message) -> some View {
        let mine = m.turn.role == "user"
        return VStack(alignment: .leading, spacing: 6) {
            Text(mine ? "你 You" : "老师 Tutor").font(.caption.bold()).foregroundStyle(mine ? Theme.slate : Theme.jade)
            if let lines = m.lines {
                ForEach(lines.indices, id: \.self) { GlossedLine(line: lines[$0], english: glosses) }
                Button { Speaker.chinese(m.spoken) } label: { Image(systemName: "speaker.wave.2") }
                    .accessibilityLabel("Read the reply aloud")
            } else {
                Text(m.turn.content)
            }
        }
        .padding(12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(mine ? Theme.slate.opacity(0.12) : Theme.jade.opacity(0.10), in: .rect(cornerRadius: 12))
    }

    private var compose: some View {
        HStack {
            TextField("写中文或英文 Write in Chinese or English", text: $draft, axis: .vertical)
                .lineLimit(1...4)
                .textFieldStyle(.roundedBorder)
                .accessibilityIdentifier("chat.input")
            Button { Task { await send() } } label: { Image(systemName: "paperplane.fill") }
                .accessibilityLabel("Send")
                .accessibilityIdentifier("chat.send")
                .disabled(waiting || account.claude == nil || draft.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
        }
        .padding()
        .background(.bar)
    }

    /// The box after a message couldn't be sent: the message, then anything
    /// typed since.
    nonisolated static func giveBack(_ sent: String, to typed: String) -> String {
        typed.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty ? sent : sent + "\n" + typed
    }

    private func send() async {
        guard !waiting, let claude = account.claude else { return }
        let text = draft.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !text.isEmpty else { return }
        let history = messages.map(\.turn)
        waiting = true
        note = nil
        defer { waiting = false }
        messages.append(Message(turn: ChatTurn(role: "user", content: text)))
        draft = ""
        do {
            let r = try await engine.chat(text, after: history, via: claude)
            messages.append(Message(turn: ChatTurn(role: "assistant", content: r.reply), lines: r.lines, spoken: r.spoken))
            Speaker.chinese(r.spoken)
        } catch {
            // Let the learner try again: the message goes back in the box.
            messages.removeLast()
            draft = Self.giveBack(text, to: draft)
            note = ClaudeTrouble.explain(error)
        }
    }
}
