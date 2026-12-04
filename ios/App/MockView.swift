import SwiftUI

/// The mock test, as the engine's MockTest() reports it (mobile/mock.go).
struct MockTest: Decodable, Equatable, Sendable {
    struct Item: Decodable, Equatable, Sendable {
        let kind: String // heardWord, heardMeaning, gap, passage, tiles or compose
        let audio: String?
        let text: String?
        let tokens: [Reading.Token]?
        let prompt: String
        let choices: [String]?
        let choicePinyin: [String]?
        let tiles: [String]?
        let tilePinyin: [String]?
        let placed: [Int]
        let sentence: String?
    }
    struct Section: Decodable, Equatable, Sendable { let name: String; let score: Int; let skipped: Bool?; let why: String? }
    struct Past: Decodable, Equatable, Sendable { let date: String; let level: Int; let total: Int; let max: Int; let passed: Bool; let sections: [Section] }
    let sitting: Bool
    let level: Int?
    let section: String?
    let number: Int?
    let of: Int?
    let secondsLeft: Int?
    let item: Item?
    let last: String?
    let early: Bool?
    let done: Bool?
    let sections: [Section]?
    let total: Int?
    let most: Int?
    let passMark: Int?
    let passed: Bool?
    let verdict: String?
    let past: [Past]
    let saveError: String?

    var answering: Bool { sitting && done != true && item != nil }
}

extension Engine {
    func mockTest() async throws -> MockTest { try await decode(MockTest.self) { h, e in h.core.mockTest(e) } }
    func startMock(level: Int, audible: Bool, graded: Bool) async throws -> MockTest {
        try await decode(MockTest.self) { h, e in h.core.startMock(level, audible: audible, graded: graded, error: e) }
    }
    func mockChoose(_ i: Int) async throws -> MockTest { try await decode(MockTest.self) { h, e in h.core.mockChoose(i, error: e) } }
    func mockPlace(_ i: Int) async throws -> MockTest { try await decode(MockTest.self) { h, e in h.core.mockPlace(i, error: e) } }
    func mockUndo() async throws -> MockTest { try await decode(MockTest.self) { h, e in h.core.mockUndo(e) } }
    func mockTick() async throws -> MockTest { try await decode(MockTest.self) { h, e in h.core.mockTick(e) } }
    func leaveMock() async { try? await call { h in h.core.leaveMock() } }

    /// Sends the written sentence to Claude through the game's server.
    func gradeMock(_ answer: String) async throws -> MockTest {
        let server = Account.server, token = Account.storedToken() ?? ""
        return try await decode(MockTest.self) { h, e in h.core.gradeMock(server, token: token, answer: answer, error: e) }
    }
}

/// 模拟考: a timed paper in the HSK format made from the wiki, by the Mac's
/// rules. Listening is spoken with the phone's voice and left out when
/// voices are off; the written sentence is graded by Claude through the
/// game's server, and set only when the phone is signed in to it.
struct MockTestScreen: View {
    @Environment(Engine.self) private var engine
    @State private var test: MockTest?
    @State private var deadline = Date.now
    @State private var sentence = ""
    @State private var grading = false
    @State private var pinyin: Bool?
    @State private var failed: String?

    private var signedIn: Bool { !Account.server.isEmpty && Account.storedToken() != nil }
    private var showPinyin: Bool { pinyin ?? (test?.early == true) }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                if let failed { Text(failed).foregroundStyle(Theme.cinnabar) }
                if let t = test {
                    if t.answering, let it = t.item { sitting(t, it) } else if t.done == true { marks(t) } else { pick(t) }
                } else if failed == nil {
                    ProgressView()
                }
            }
            .padding()
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .navigationTitle("模拟考 Mock test")
        .task { await run { try await engine.mockTest() } }
        .task(id: "\(test?.section ?? "")\(test?.level ?? 0)") { await waitForTime() }
        .onDisappear { if test?.answering == true { Task { await engine.leaveMock() } } }
    }

    /// Ends the section once its time is up.
    private func waitForTime() async {
        guard test?.answering == true else { return }
        let left = deadline.timeIntervalSinceNow
        if left > 0 { try? await Task.sleep(for: .seconds(left + 0.2)) }
        guard !Task.isCancelled, test?.answering == true else { return }
        await run { try await engine.mockTick() }
    }

    private func pick(_ t: MockTest) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("A timed paper in the HSK format, made from the wiki's own pages: listening (10, spoken aloud), reading (15) and writing (3 sentences of word tiles, and one sentence for Claude). About 15 minutes; a pass is 60% of the maximum. Sit it monthly to see whether the level check's estimate holds.")
                .font(.subheadline)
            if !SoundSettings.voices {
                Text("Voices are off (Settings), so the listening section will be left out.").font(.footnote).foregroundStyle(Theme.ochre)
            }
            if !signedIn {
                Text("The written sentence is graded by Claude through the game's server. This iPhone isn't signed in (Settings), so writing is the three tile sentences only.")
                    .font(.footnote).foregroundStyle(Theme.ochre)
                    .accessibilityIdentifier("mock.noServer")
            }
            HStack {
                ForEach([4, 5], id: \.self) { level in
                    Button { Task { await run { try await engine.startMock(level: level, audible: SoundSettings.voices, graded: signedIn) } } } label: {
                        Text("HSK\(level)").frame(maxWidth: .infinity, minHeight: 36)
                    }
                    .buttonStyle(.borderedProminent).tint(level == 4 ? Theme.jade : Theme.slate)
                    .accessibilityIdentifier("mock.start.\(level)")
                }
            }
            past(t)
        }
    }

    @ViewBuilder private func past(_ t: MockTest) -> some View {
        if let e = t.saveError {
            Text("Couldn't save the sitting: \(e)").font(.footnote).foregroundStyle(Theme.cinnabar)
            // Reading the mock test again saves what wasn't.
            Button("Try again") { Task { await run { try await engine.mockTest() } } }
                .font(.footnote).accessibilityIdentifier("mock.save")
        }
        if t.past.isEmpty {
            Text("No sittings yet.").font(.footnote).foregroundStyle(.secondary)
        } else {
            Text("Past sittings").font(.headline)
            ForEach(Array(t.past.enumerated()), id: \.offset) { _, p in
                HStack {
                    Text("\(p.date) HSK\(p.level)").font(.footnote.monospacedDigit())
                    Spacer()
                    Text("\(p.total)/\(p.max)").font(.footnote.monospacedDigit())
                    verdict(p.passed).font(.footnote)
                }
            }
        }
    }

    private func verdict(_ passed: Bool) -> Text {
        passed ? Text("合格 pass").foregroundStyle(Theme.jade) : Text("不合格 not yet").foregroundStyle(Theme.cinnabar)
    }

    private func sitting(_ t: MockTest, _ it: MockTest.Item) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text("\(t.section ?? "") · HSK\(t.level ?? 0) · \(t.number ?? 0) of \(t.of ?? 0)").font(.headline)
                    .accessibilityIdentifier("mock.section")
                Spacer()
                TimelineView(.periodic(from: .now, by: 1)) { _ in
                    let s = max(Int(deadline.timeIntervalSinceNow.rounded(.up)), 0)
                    Text(String(format: "%d:%02d left", s / 60, s % 60)).font(.caption.monospacedDigit()).foregroundStyle(.secondary)
                }
            }
            HStack {
                if it.audio != nil {
                    Button { Speaker.chinese(it.audio ?? "") } label: { Label("Hear again", systemImage: "speaker.wave.2") }
                        .buttonStyle(.bordered).accessibilityIdentifier("mock.hear")
                }
                Spacer()
                Toggle("拼音", isOn: Binding(get: { showPinyin }, set: { pinyin = $0 }))
                    .toggleStyle(.button).font(.caption).accessibilityIdentifier("mock.pinyin")
            }
            if let toks = it.tokens, !toks.isEmpty { passage(toks, text: it.text ?? "") }
            Text(it.prompt).font(.title3.weight(.semibold)).accessibilityIdentifier("mock.prompt")
            switch it.kind {
            case "tiles": tiles(it)
            case "compose": compose
            default: choices(it)
            }
            if let last = t.last, !last.isEmpty {
                Text("Last: \(last)").font(.footnote).lineLimit(4)
                    .foregroundStyle(last.hasPrefix("✓") || last.hasPrefix("2/") ? Theme.jade : .secondary)
                    .accessibilityIdentifier("mock.last")
            }
            Text("Leaving stops the paper; nothing is saved.").font(.caption).foregroundStyle(.secondary)
        }
        .onAppear { speak(it) }
        .onChange(of: "\(t.section ?? "")\(t.number ?? 0)") { speak(it) }
    }

    private func speak(_ it: MockTest.Item) {
        if let a = it.audio { Speaker.chinese(a) }
    }

    private func passage(_ toks: [Reading.Token], text: String) -> some View {
        FlowLayout(spacing: 2, lineSpacing: 6) {
            ForEach(Array(toks.enumerated()), id: \.offset) { _, tok in
                VStack(spacing: 0) {
                    if showPinyin { Group { if let p = tok.pinyin { Pinyin.coloured(p) } else { Text(" ") } }.font(.caption2) }
                    Text(tok.text).font(.system(size: 22))
                }
            }
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(text)
        .accessibilityIdentifier("mock.text")
    }

    private func choices(_ it: MockTest.Item) -> some View {
        ForEach(Array((it.choices ?? []).enumerated()), id: \.offset) { i, c in
            Button { Task { await run { try await engine.mockChoose(i) } } } label: {
                VStack(spacing: 0) {
                    if showPinyin, let py = it.choicePinyin, i < py.count, !py[i].isEmpty { Pinyin.coloured(py[i]).font(.caption2) }
                    Text(c).multilineTextAlignment(.center)
                }
                .frame(maxWidth: .infinity, minHeight: 36)
            }
            .buttonStyle(.bordered).tint(Theme.slate)
            .accessibilityIdentifier("mock.choice.\(i)")
        }
    }

    private func tiles(_ it: MockTest.Item) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            Text((it.sentence ?? "") + "＿").font(.system(size: 24)).accessibilityIdentifier("mock.sentence")
            FlowLayout(spacing: 8, lineSpacing: 8) {
                ForEach(Array((it.tiles ?? []).enumerated()), id: \.offset) { i, tile in
                    Button { Task { await run { try await engine.mockPlace(i) } } } label: {
                        VStack(spacing: 0) {
                            if showPinyin, let py = it.tilePinyin, i < py.count { Pinyin.coloured(py[i]).font(.caption2) }
                            Text(tile).font(.title3)
                        }
                    }
                    .buttonStyle(.bordered).tint(Theme.ochre)
                    .disabled(it.placed.contains(i))
                    .accessibilityIdentifier("mock.tile.\(i)")
                }
            }
            Button("Undo") { Task { await run { try await engine.mockUndo() } } }
                .disabled(it.placed.isEmpty).accessibilityIdentifier("mock.undo")
        }
    }

    private var compose: some View {
        VStack(alignment: .leading, spacing: 8) {
            TextField("写一个句子", text: $sentence).textFieldStyle(.roundedBorder).font(.title3)
                .accessibilityIdentifier("mock.write")
            HStack {
                Button("Send to Claude") {
                    Task {
                        grading = true
                        await run { try await engine.gradeMock(sentence.trimmingCharacters(in: .whitespaces)) }
                        grading = false
                        sentence = ""
                    }
                }
                .buttonStyle(.borderedProminent).tint(Theme.jade)
                .disabled(grading || sentence.trimmingCharacters(in: .whitespaces).isEmpty)
                .accessibilityIdentifier("mock.send")
                if grading { ProgressView(); Text("Claude is grading, through the game's server…").font(.caption) }
            }
        }
    }

    private func marks(_ t: MockTest) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("模拟考 · HSK\(t.level ?? 0)").font(Theme.heading(22))
            ForEach(t.sections ?? [], id: \.name) { s in
                LabeledContent(s.name, value: s.skipped == true ? "skipped: \(s.why ?? "")" : "\(s.score) / 100")
            }
            if let most = t.most, most > 0 {
                HStack {
                    Text("Total \(t.total ?? 0) / \(most) · pass mark \(t.passMark ?? 0)").font(.headline)
                        .accessibilityIdentifier("mock.total")
                    verdict(t.passed == true)
                }
                if let v = t.verdict { Text(v).font(.subheadline) }
            } else {
                Text("Nothing could be sat: the wiki needs more pages at this level.").font(.subheadline)
            }
            if let last = t.last, !last.isEmpty { Text("Last: \(last)").font(.footnote).foregroundStyle(.secondary) }
            Button("Another sitting") { Task { await engine.leaveMock(); await run { try await engine.mockTest() } } }
                .buttonStyle(.bordered).accessibilityIdentifier("mock.again")
            past(t)
        }
    }

    private func run(_ get: () async throws -> MockTest) async {
        let before = test
        do {
            let t = try await get()
            if before?.answering == true, let last = t.last, last != before?.last, !last.isEmpty {
                (last.hasPrefix("✓") || last.hasPrefix("2/") ? Cue.right : Cue.wrong).play()
            }
            deadline = .now + Double(t.secondsLeft ?? 0)
            test = t
            failed = nil
        } catch {
            failed = "Couldn't run the mock test: \(error.localizedDescription)"
        }
    }
}
