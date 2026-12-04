import SwiftUI

/// 谈心 Talking with a companion, by the Mac's rules: they speak in their
/// own voice around three words being studied and grade each reply; real
/// Chinese that uses the words raises the bond. Claude speaks for them
/// through the game's server; when it can't be reached the screen says why.
struct BondTalkView: View {
    let name: String
    @Environment(Engine.self) private var engine
    @Environment(\.dismiss) private var dismiss
    @State private var talk: PartyTalk?
    @State private var text = ""
    @State private var waiting = true
    @State private var trouble: String?
    @State private var pinyin: Bool?

    var body: some View {
        VStack(spacing: 0) {
            if let talk {
                words(talk)
                ScrollViewReader { proxy in
                    ScrollView {
                        VStack(alignment: .leading, spacing: 12) {
                            ForEach(Array(talk.lines.enumerated()), id: \.offset) { i, l in line(talk, l).id(i) }
                            if waiting { Text("\(name) is thinking…").font(.footnote).foregroundStyle(.secondary) }
                        }
                        .padding()
                        .frame(maxWidth: .infinity, alignment: .leading)
                    }
                    .onChange(of: talk.lines.count) { proxy.scrollTo(talk.lines.count - 1, anchor: .bottom) }
                }
                if let note = talk.note { Text(note).font(.footnote).foregroundStyle(Theme.ochre).padding(.horizontal).accessibilityIdentifier("talk.note") }
                if let trouble { Text(trouble).font(.footnote).foregroundStyle(Theme.cinnabar).accessibilityIdentifier("talk.failed").padding(.horizontal) }
                composer
            } else if let trouble {
                ClaudeAway(message: trouble).accessibilityIdentifier("talk.trouble")
            } else {
                ProgressView("\(name) is thinking…").frame(maxHeight: .infinity)
            }
        }
        .navigationTitle("谈心 \(name)")
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarLeading) {
                Button("Done") { Task { await engine.endTalk(); dismiss() } }.accessibilityIdentifier("talk.done")
            }
            ToolbarItem(placement: .topBarTrailing) {
                Toggle("拼音", isOn: Binding(get: { pinyin ?? engine.early }, set: { pinyin = $0 })).toggleStyle(.button)
            }
        }
        .task {
            do { talk = try await engine.startTalk(name) } catch { trouble = error.localizedDescription }
            waiting = false
        }
    }

    private func words(_ t: PartyTalk) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text("Use these words:").font(.caption.bold()).foregroundStyle(Theme.ochre)
            ForEach(t.words, id: \.self) { w in
                (Text(w.chinese + "  ").font(.headline) + Pinyin.coloured(w.pinyin) + Text("  " + w.english).foregroundStyle(.secondary)).font(.subheadline)
            }
            Text("Bond from talk today: +\(t.gained), up to \(t.cap) a day").font(.caption2).foregroundStyle(.secondary)
        }
        .padding()
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(.background.secondary)
    }

    @ViewBuilder private func line(_ t: PartyTalk, _ l: PartyTalk.Line) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(l.you == true ? "你" : t.with).font(.caption.bold()).foregroundStyle(l.you == true ? Theme.slate : Theme.cinnabar)
            if l.you == true {
                Text(l.text).font(.body)
            } else {
                BondGlossedLine(tokens: l.tokens, pinyin: pinyin ?? engine.early, size: 20)
            }
        }
    }

    private var composer: some View {
        HStack {
            TextField("回答 Reply in Chinese", text: $text, axis: .vertical)
                .textFieldStyle(.roundedBorder)
                .submitLabel(.send)
                .onSubmit(send)
                .accessibilityIdentifier("talk.input")
            Button("Send", action: send).buttonStyle(.borderedProminent).tint(Theme.cinnabar)
                .disabled(waiting || text.trimmingCharacters(in: .whitespaces).isEmpty)
                .accessibilityIdentifier("talk.send")
        }
        .padding()
    }

    private func send() {
        let said = text
        guard !waiting, !said.trimmingCharacters(in: .whitespaces).isEmpty else { return }
        waiting = true
        let before = talk?.lines.count ?? 0
        Task {
            do {
                let t = try await engine.talkSay(said)
                talk = t
                trouble = nil
                // Sent and answered; when Claude couldn't answer, the reply stays to send again.
                if t.lines.count > before { text = "" }
            } catch { trouble = error.localizedDescription }
            waiting = false
        }
    }
}

/// 成语接龙 The idiom-chain duel, by the Mac's rules: the companion opens,
/// and each idiom must start where the last one ended (a homophone counts).
/// Three misses end it; six links, or stumping the companion, win it. Claude
/// referees through the game's server.
struct IdiomDuelView: View {
    let name: String
    @Environment(Engine.self) private var engine
    @Environment(\.dismiss) private var dismiss
    @State private var duel: IdiomDuel?
    @State private var text = ""
    @State private var waiting = true
    @State private var trouble: String?
    @State private var unsaved: String?

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                if let duel {
                    board(duel)
                    if let trouble { Text(trouble).font(.footnote).foregroundStyle(Theme.cinnabar).accessibilityIdentifier("duel.failed") }
                } else if let trouble {
                    ClaudeAway(message: trouble).accessibilityIdentifier("duel.trouble")
                } else {
                    ProgressView("\(name) picks an opening idiom…")
                }
            }
            .padding()
        }
        .navigationTitle("成语接龙 \(name)")
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarLeading) {
                Button("Done") { end() }.accessibilityIdentifier("duel.done")
            }
        }
        .alert("The duel wasn't saved", isPresented: Binding(get: { unsaved != nil }, set: { if !$0 { unsaved = nil } })) {
            Button("Try again") { end() }
            // The engine keeps it, and saves it when the next duel starts.
            Button("Leave", role: .cancel) { dismiss() }
        } message: {
            Text(unsaved ?? "")
        }
        .task {
            do { duel = try await engine.startDuel(name) } catch { trouble = error.localizedDescription }
            waiting = false
        }
    }

    private func end() {
        Task {
            do {
                try await engine.endDuel()
                dismiss()
            } catch { unsaved = error.localizedDescription }
        }
    }

    @ViewBuilder private func board(_ d: IdiomDuel) -> some View {
        HStack {
            Text(String(repeating: "♥", count: d.lives) + String(repeating: "·", count: max(d.maxLives - d.lives, 0)))
                .foregroundStyle(Theme.cinnabar).accessibilityIdentifier("duel.lives")
            Spacer()
            Text("links \(d.links)/\(d.toWin)").font(.subheadline.monospacedDigit())
        }
        if !d.chain.isEmpty {
            Text(d.chain.joined(separator: " → ") + " →").font(.footnote).foregroundStyle(.secondary)
        }
        if let last = d.last {
            VStack(alignment: .leading, spacing: 2) {
                Pinyin.coloured(last.pinyin).font(.subheadline)
                Text(last.text).font(.system(size: 40, weight: .semibold)).accessibilityIdentifier("duel.last")
                Text(last.meaning).font(.callout).foregroundStyle(.secondary)
            }
            if let end = last.text.last {
                Text("Answer with an idiom that starts with \(String(end)) (or a homophone).").font(.caption).foregroundStyle(.secondary)
            }
        }
        if let h = d.hint {
            HStack(alignment: .firstTextBaseline) {
                Text("Hint").font(.caption.bold()).foregroundStyle(Theme.ochre)
                Text(h.text).font(.title3)
                Pinyin.coloured(h.pinyin).font(.footnote)
                Text(h.meaning).font(.footnote).foregroundStyle(.secondary)
            }
        }
        if d.over == true {
            Text(d.won == true ? "You win the duel! +\(d.pay) 铜钱. Every idiom met joins your reviews."
                               : "Out of lives. Every idiom met joins your reviews; try again tomorrow or now.")
                .font(.headline).foregroundStyle(d.won == true ? Theme.jade : Theme.cinnabar)
                .accessibilityIdentifier("duel.result")
        } else {
            HStack {
                TextField("成语 four characters", text: $text)
                    .textFieldStyle(.roundedBorder).font(.title3)
                    .submitLabel(.go).onSubmit { move(text) }
                    .accessibilityIdentifier("duel.input")
                Button("Play") { move(text) }.buttonStyle(.borderedProminent).tint(Theme.cinnabar)
                    .disabled(waiting || text.isEmpty)
                    .accessibilityIdentifier("duel.play")
            }
            Button { move(nil) } label: { Label("Hint (that link earns no bond)", systemImage: "lightbulb") }
                .buttonStyle(.bordered).disabled(waiting)
                .accessibilityIdentifier("duel.hint")
        }
        if waiting { Text("\(name) thinks…").font(.footnote).foregroundStyle(.secondary) }
        if let note = d.note, !note.isEmpty {
            Text(note).font(.footnote).foregroundStyle(Theme.ochre).accessibilityIdentifier("duel.note")
        }
    }

    private func move(_ typed: String?) {
        guard !waiting else { return }
        waiting = true
        let before = (duel?.links, duel?.lives)
        Task {
            do {
                let d = try await engine.duel(play: typed)
                duel = d
                trouble = nil
                // Judged, right or wrong: the box clears for the next idiom.
                if typed != nil, d.links != before.0 || d.lives != before.1 { text = "" }
            } catch { trouble = error.localizedDescription }
            waiting = false
        }
    }
}

/// Why something Claude does can't happen now, said plainly, with the way
/// to put it right.
struct ClaudeAway: View {
    let message: String

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Label("Claude isn't reachable", systemImage: "wifi.exclamationmark").font(.headline).foregroundStyle(Theme.cinnabar)
            Text(message).font(.body)
            Text("Everything else in the game works without it.").font(.footnote).foregroundStyle(.secondary)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding()
    }
}
