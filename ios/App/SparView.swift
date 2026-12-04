import SwiftUI

/// Sparring (成语接龙) with a companion, as the Mac's party screen duels:
/// they open with an idiom, and each answer starts where the last ended (a
/// homophone counts). Claude referees and plays the companion. Three misses
/// end it; six links, or stumping them, win it. Each idiom met joins the
/// reviews, and links raise the bond.
struct SparView: View {
    @Environment(Engine.self) private var engine
    @Environment(Account.self) private var account
    @State private var partners: [SparPartner] = []
    @State private var note: String?
    @State private var starting: String?
    @State private var duel: Duel?

    var body: some View {
        List {
            Section {
                Text("Your companion plays a four-character idiom; you answer with one that starts with its last character. 一心一意 → 意气风发.")
                    .font(.footnote).foregroundStyle(.secondary)
                if account.claude == nil {
                    Text(ClaudeTrouble.signedOut("Sparring with the party")).font(.footnote).foregroundStyle(.secondary)
                        .accessibilityIdentifier("spar.trouble")
                }
                if let note { Text(note).font(.footnote).foregroundStyle(Theme.cinnabar) }
            }
            Section("师徒 Who to spar with") {
                ForEach(partners, id: \.self) { p in
                    Button { Task { await start(p) } } label: {
                        HStack {
                            VStack(alignment: .leading, spacing: 2) {
                                Text("\(p.name) \(p.english)").font(.headline)
                                if let why = p.why { Text(why).font(.caption).foregroundStyle(.secondary) }
                            }
                            Spacer()
                            if starting == p.name { ProgressView() }
                        }
                    }
                    .disabled(p.why != nil || account.claude == nil || starting != nil)
                }
            }
        }
        .navigationTitle("成语接龙 Spar")
        .navigationDestination(item: $duel) { DuelView(duel: $0) }
        .task {
            do { partners = try await engine.sparPartners() } catch { note = error.localizedDescription }
        }
    }

    private func start(_ p: SparPartner) async {
        guard let claude = account.claude else { return }
        starting = p.name
        note = nil
        defer { starting = nil }
        do {
            let d = try await engine.sparStart(with: p.name, via: claude)
            Speaker.chinese(d.last.text)
            duel = d
        } catch {
            note = "\(p.name) couldn't open the duel. " + ClaudeTrouble.explain(error)
        }
    }
}

extension Duel: Hashable, Identifiable {
    var id: String { json }
    func hash(into h: inout Hasher) { h.combine(json) }
}

/// One duel in play.
struct DuelView: View {
    @Environment(Engine.self) private var engine
    @Environment(Account.self) private var account
    @State var duel: Duel
    @State private var answer = ""
    @State private var waiting = false
    @State private var trouble: String?

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                score
                if duel.chain.count > 1 {
                    Text(duel.chain.dropLast().joined(separator: " → ") + " →").font(.footnote).foregroundStyle(.secondary)
                }
                idiom(duel.last, size: 40)
                if let h = duel.hint { hint(h) }
                if !duel.note.isEmpty { Text(duel.note).font(.callout) }
                if let trouble { Text(trouble).font(.footnote).foregroundStyle(Theme.cinnabar) }
                if duel.over { ending } else { play }
            }
            .padding()
        }
        .navigationTitle("与\(duel.with) Spar with \(duel.with)")
        .navigationBarTitleDisplayMode(.inline)
        .onDisappear {
            if !duel.over || duel.saveError != nil { Task { try? await engine.sparEnd(duel) } }
        }
    }

    private var score: some View {
        HStack {
            Text(String(repeating: "♥", count: duel.lives) + String(repeating: "·", count: max(Duel.lives - duel.lives, 0)))
                .foregroundStyle(Theme.cinnabar)
                .accessibilityLabel("\(duel.lives) lives")
            Spacer()
            Text("links \(duel.links)/\(Duel.links)").font(.footnote.monospacedDigit())
        }
    }

    private func idiom(_ i: Idiom, size: CGFloat) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack {
                Ruby(chinese: i.text, pinyin: i.pinyin, size: size)
                Button { Speaker.chinese(i.text) } label: { Image(systemName: "speaker.wave.2") }
                    .accessibilityLabel("Read the idiom aloud")
            }
            Text(i.meaning).font(.callout).foregroundStyle(.secondary)
        }
    }

    private func hint(_ h: Idiom) -> some View {
        let first = h.text.first.map(String.init) ?? ""
        return VStack(alignment: .leading, spacing: 2) {
            Text("Hint (no bond for this link)").font(.caption.bold()).foregroundStyle(Theme.ochre)
            Text(first + String(repeating: "□", count: max(h.text.count - 1, 0))).font(.title2)
            Text("\(h.pinyin) · \(h.meaning)").font(.caption).foregroundStyle(.secondary)
        }
    }

    private var play: some View {
        VStack(alignment: .leading, spacing: 10) {
            TextField("Your idiom, starting with \(duel.last.text.last.map(String.init) ?? "")", text: $answer)
                .textFieldStyle(.roundedBorder)
                .accessibilityIdentifier("spar.input")
            HStack {
                Button("Play") { Task { await move { try await engine.sparPlay(answer, in: duel, via: $0) } } }
                    .buttonStyle(.borderedProminent).tint(Theme.jade)
                    .disabled(waiting || answer.isEmpty)
                Button("Hint") { Task { await move { try await engine.sparHint(in: duel, via: $0) } } }
                    .buttonStyle(.bordered)
                    .disabled(waiting || duel.hint != nil)
                if waiting { ProgressView() }
            }
        }
    }

    private var ending: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(duel.won ? "You win the duel! +\(Duel.winPay) 铜钱. Every idiom met joins your reviews."
                          : "Out of lives. Every idiom met joins your reviews; spar again any time.")
                .font(.headline).foregroundStyle(duel.won ? Theme.jade : Theme.cinnabar)
            if let saveError = duel.saveError {
                Text("This duel couldn't be saved: \(saveError)").font(.footnote).foregroundStyle(Theme.cinnabar)
                    .accessibilityIdentifier("spar.saveError")
                Button("Save again") { Task { await saveAgain() } }
                    .buttonStyle(.bordered)
                    .disabled(waiting)
            }
        }
    }

    private func saveAgain() async {
        waiting = true
        defer { waiting = false }
        do {
            try await engine.sparEnd(duel)
            duel.saveError = nil
            trouble = nil
        } catch {
            trouble = "Still couldn't save it: " + error.localizedDescription
        }
    }

    private func move(_ ask: (ClaudeSession) async throws -> Duel) async {
        guard let claude = account.claude else {
            trouble = ClaudeTrouble.signedOut("Sparring")
            return
        }
        waiting = true
        trouble = nil
        defer { waiting = false }
        do {
            let before = duel.last.text
            duel = try await ask(claude)
            answer = ""
            if duel.last.text != before { Speaker.chinese(duel.last.text) }
            if duel.over { (duel.won ? Cue.victory : Cue.defeat).play() }
        } catch {
            let message = error.localizedDescription
            trouble = message.contains("four characters") ? "A 成语 here has four characters." : ClaudeTrouble.explain(message: message)
        }
    }
}
