import AVFoundation
import AudioToolbox
import Speech
import SwiftUI
import TuiLaoShiCore

/// The learner's settings that sound and display follow, as last read
/// from the engine (they live in the progress file and sync with the Mac).
@MainActor
enum SoundSettings {
    static var voices = !ProcessInfo.processInfo.arguments.contains("-quiet")
    static var cues = !ProcessInfo.processInfo.arguments.contains("-quiet")
    static var toneColours = true
}

/// Reads text aloud in the system's Mandarin or English voice, the phone's
/// stand-in for the Mac's say. Silent when voices are off.
@MainActor
enum Speaker {
    private static let synth = AVSpeechSynthesizer()

    static func chinese(_ text: String) { say(text, "zh-CN") }
    static func english(_ text: String) { say(text, "en-US") }

    static func stop() { synth.stopSpeaking(at: .immediate) }

    private static func say(_ text: String, _ language: String) {
        guard SoundSettings.voices, !text.isEmpty else { return }
        let u = AVSpeechUtterance(string: text)
        u.voice = AVSpeechSynthesisVoice(language: language)
        u.rate = AVSpeechUtteranceDefaultSpeechRate * 0.9
        synth.stopSpeaking(at: .immediate)
        synth.speak(u)
    }
}

/// Short cues for game events, with the phone's own system sounds, as the
/// Mac uses its system sounds (internal/audio/sfx.go). Silent when cues are off.
enum Cue: SystemSoundID {
    case right = 1057
    case wrong = 1053
    case coins = 1103
    case levelUp = 1025

    @MainActor func play() {
        if SoundSettings.cues { AudioServicesPlaySystemSound(rawValue) }
    }
}

/// A shadowed line, scored character by character by the Go engine.
struct ShadowResult: Decodable, Equatable {
    struct Char: Decodable, Equatable {
        let char: String
        let heard: Bool
    }
    let chars: [Char]
    let percent: Int
}

/// What hears a shadowed line: the phone's microphone and Apple's speech
/// recognition, or a stand-in in tests.
@MainActor
protocol ShadowEar: AnyObject {
    /// Asks for what listening needs; says what is missing, or nil.
    func permission() async -> String?
    /// Starts listening, reporting the words heard so far.
    func listen(_ heard: @escaping @MainActor (String) -> Void) throws
    /// Stops recording; the last words may still be reported.
    func stop()
    /// Lets the recogniser go, with the audio session as it was.
    func close()
}

/// Hears Mandarin with Apple's speech recognition, on the device where it can.
@MainActor
final class Microphone: ShadowEar {
    private struct Unavailable: LocalizedError { let errorDescription: String? }

    private let audio = AVAudioEngine()
    private var tapped = false
    private var task: SFSpeechRecognitionTask?
    private var request: SFSpeechAudioBufferRecognitionRequest?
    private var before: (AVAudioSession.Category, AVAudioSession.Mode, AVAudioSession.CategoryOptions)?
    private let recognizer = SFSpeechRecognizer(locale: Locale(identifier: "zh-CN"))

    func permission() async -> String? {
        let speech = await withCheckedContinuation { c in
            SFSpeechRecognizer.requestAuthorization { c.resume(returning: $0) }
        }
        guard speech == .authorized else {
            return "Shadowing needs speech recognition: allow it in Settings › 推老师."
        }
        guard await AVAudioApplication.requestRecordPermission() else {
            return "Shadowing needs the microphone: allow it in Settings › 推老师."
        }
        guard let recognizer, recognizer.isAvailable else {
            return "Mandarin speech recognition isn't available on this iPhone right now."
        }
        return nil
    }

    func listen(_ heard: @escaping @MainActor (String) -> Void) throws {
        let session = AVAudioSession.sharedInstance()
        before = (session.category, session.mode, session.categoryOptions)
        try session.setCategory(.playAndRecord, mode: .measurement, options: [.duckOthers, .defaultToSpeaker])
        try session.setActive(true, options: .notifyOthersOnDeactivation)
        let request = SFSpeechAudioBufferRecognitionRequest()
        request.shouldReportPartialResults = true
        request.requiresOnDeviceRecognition = recognizer?.supportsOnDeviceRecognition ?? false
        self.request = request
        let input = audio.inputNode
        let format = input.outputFormat(forBus: 0)
        guard format.sampleRate > 0 else { throw Unavailable(errorDescription: "no microphone was found") }
        // A bus takes one tap: a second is an exception.
        input.installTap(onBus: 0, bufferSize: 1024, format: format) { buffer, _ in
            request.append(buffer)
        }
        tapped = true
        audio.prepare()
        try audio.start()
        task = recognizer?.recognitionTask(with: request) { result, _ in
            guard let text = result?.bestTranscription.formattedString else { return }
            Task { @MainActor in heard(text) }
        }
    }

    func stop() {
        audio.stop()
        if tapped { audio.inputNode.removeTap(onBus: 0) }
        tapped = false
        request?.endAudio()
    }

    func close() {
        stop()
        task?.cancel()
        task = nil
        request = nil
        guard let before else { return }
        self.before = nil
        let session = AVAudioSession.sharedInstance()
        try? session.setActive(false, options: .notifyOthersOnDeactivation)
        try? session.setCategory(before.0, mode: before.1, options: before.2)
    }
}

/// Shadowing: the learner says a line back, the ear hears it in Mandarin,
/// and the engine scores it by character, as the Mac does with
/// whisper.cpp. It listens only between start and stop, and never once
/// closed.
@MainActor @Observable
final class Shadower {
    enum State: Equatable {
        case idle
        case asking
        case listening
        case settling
        case scored(heard: String, ShadowResult)
        case failed(String)

        /// Between the tap on Speak and the score.
        var busy: Bool { self == .asking || self == .listening || self == .settling }
    }

    private(set) var state = State.idle
    private var heard = ""
    private var run = 0 // the attempt under way: what an earlier one reports late is dropped
    private let ear: any ShadowEar
    private let settle: Duration

    init(ear: any ShadowEar = Microphone(), settle: Duration = .milliseconds(600)) {
        self.ear = ear
        self.settle = settle
    }

    /// Asks for the microphone and speech recognition, then listens.
    func start() async {
        guard !state.busy else { return }
        run += 1
        let mine = run
        state = .asking
        let missing = await ear.permission()
        guard run == mine else { return }
        if let missing {
            state = .failed(missing)
            return
        }
        heard = ""
        do {
            try ear.listen { [weak self] text in
                if let self, self.run == mine { self.heard = text }
            }
            state = .listening
        } catch {
            ear.close()
            state = .failed("Couldn't start listening: \(error.localizedDescription)")
        }
    }

    /// Stops listening and scores what was heard against line.
    func stop(scoring line: String) async {
        guard state == .listening else { return }
        let mine = run
        state = .settling
        ear.stop()
        // Give the recognizer a moment to settle its last words.
        try? await Task.sleep(for: settle)
        guard run == mine else { return }
        ear.close()
        do {
            state = .scored(heard: heard, try Self.score(line: line, heard: heard))
        } catch {
            state = .failed("Couldn't score that: \(error.localizedDescription)")
        }
    }

    /// Stops whatever is under way: the screen is closing.
    func close() {
        run += 1
        ear.close()
        state = .idle
    }

    nonisolated static func score(line: String, heard: String) throws -> ShadowResult {
        var error: NSError?
        let json = MobileShadow(line, heard, &error)
        if let error { throw error }
        return try JSONDecoder().decode(ShadowResult.self, from: Data(json.utf8))
    }
}

/// Say a line back and see which characters were heard.
struct ShadowView: View {
    let line: String
    let pinyin: String
    @State private var shadower = Shadower()
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            VStack(spacing: 20) {
                Text(line).font(.system(size: 34)).multilineTextAlignment(.center)
                if !pinyin.isEmpty { Pinyin.coloured(pinyin).font(.title3.italic()) }
                Button { Speaker.chinese(line) } label: { Label("Hear it first", systemImage: "speaker.wave.2") }
                    .disabled(shadower.state.busy) // or the phone's own voice is heard and scored
                Spacer(minLength: 0)
                result
                Spacer(minLength: 0)
                button
            }
            .padding()
            .navigationTitle("跟读 Shadowing")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar { ToolbarItem(placement: .confirmationAction) { Button("Done") { dismiss() } } }
        }
        .onDisappear { shadower.close() }
    }

    @ViewBuilder
    private var result: some View {
        switch shadower.state {
        case .idle:
            Text("Tap Speak, say the line, then tap Stop.").foregroundStyle(.secondary)
        case .asking, .settling:
            ProgressView()
        case .listening:
            Label("Listening…", systemImage: "waveform").foregroundStyle(Theme.cinnabar)
        case .scored(let heard, let r):
            VStack(spacing: 8) {
                r.chars.reduce(Text("")) { $0 + Text($1.char).foregroundStyle($1.heard ? Theme.jade : Theme.cinnabar) }
                    .font(.system(size: 34))
                Text("\(r.percent)% heard").font(.title3.bold())
                Text(heard.isEmpty ? "Nothing was heard." : "Heard: \(heard)").font(.footnote).foregroundStyle(.secondary)
            }
            .onAppear { (r.percent >= 80 ? Cue.right : Cue.wrong).play() }
        case .failed(let why):
            Text(why).foregroundStyle(Theme.cinnabar).multilineTextAlignment(.center)
        }
    }

    @ViewBuilder
    private var button: some View {
        if shadower.state == .listening {
            Button("Stop") { Task { await shadower.stop(scoring: line) } }
                .buttonStyle(.borderedProminent).tint(Theme.cinnabar).controlSize(.large)
        } else {
            Button {
                Speaker.stop()
                Task { await shadower.start() }
            } label: {
                Label("Speak", systemImage: "mic")
            }
            .buttonStyle(.borderedProminent).controlSize(.large)
            .disabled(shadower.state.busy)
        }
    }
}

/// Keeps settings as they are changed, one save at a time and the newest
/// last. One that can't be saved goes back to what is saved.
@MainActor @Observable
final class SettingsKeeper {
    private(set) var shown: AppSettings?
    private(set) var error: String?
    private var saved: AppSettings?
    private var next: AppSettings?
    private var saving: Task<Void, Never>?

    func load(_ read: () async throws -> AppSettings) async {
        await saving?.value // what is read must not be older than what is shown
        do {
            let s = try await read()
            guard saving == nil else { return } // changed meanwhile
            (shown, saved, error) = (s, s, nil)
        } catch { self.error = error.localizedDescription }
    }

    func change(_ s: AppSettings, save: @escaping @MainActor (AppSettings) async throws -> Void) {
        shown = s
        next = s
        guard saving == nil else { return }
        saving = Task {
            while let s = next {
                next = nil
                do {
                    try await save(s)
                    (saved, error) = (s, nil)
                } catch {
                    // A newer change holds this one too, and is tried next.
                    if next == nil {
                        shown = saved
                        self.error = error.localizedDescription
                    }
                }
            }
            saving = nil
        }
    }

    /// Waits for the changes so far to be saved, or not.
    func settle() async { await saving?.value }
}

/// The learner's settings, shared with the Mac: read aloud, sound cues,
/// tone colours, how many words a sitting takes, new words a day, battle
/// difficulty and how reviews are spaced.
struct SettingsView: View {
    @Environment(Engine.self) private var engine
    @State private var keeper = SettingsKeeper()
    @AppStorage(PinyinSetting.key) private var showPinyin = true

    var body: some View {
        Form {
            if let s = keeper.shown {
                if let error = keeper.error {
                    Text("That wasn't saved: \(error)").foregroundStyle(Theme.cinnabar).accessibilityIdentifier("settings.unsaved")
                }
                let bind = { (kp: WritableKeyPath<AppSettings, Bool>) in
                    Binding(get: { s[keyPath: kp] }, set: { var n = s; n[keyPath: kp] = $0; save(n) })
                }
                Section("Sound and display") {
                    Toggle("Read Chinese aloud", isOn: bind(\.speech))
                    Toggle("Sound cues", isOn: bind(\.effects))
                    Toggle("Tone colours", isOn: bind(\.toneColours))
                    Toggle("Show pinyin", isOn: $showPinyin)
                }
                Section("Study") {
                    Stepper("Words a sitting: \(s.reviewChunk)", value: Binding(get: { s.reviewChunk }, set: { var n = s; n.reviewChunk = $0; save(n) }), in: 5...100, step: 5)
                    Stepper("New words a day: \(s.newWords)", value: Binding(get: { s.newWords }, set: { var n = s; n.newWords = $0; save(n) }), in: 0...50)
                    Picker("Review spacing", selection: Binding(get: { s.scheduler }, set: { var n = s; n.scheduler = $0; save(n) })) {
                        Text("Classic").tag("classic")
                        Text("FSRS").tag("fsrs")
                    }
                }
                Section("Battles") {
                    Picker("Difficulty", selection: Binding(get: { s.difficulty }, set: { var n = s; n.difficulty = $0; save(n) })) {
                        Text("Adaptive").tag("adaptive")
                        Text("Gentler").tag("gentler")
                        Text("Sterner").tag("sterner")
                    }
                }
                AccountSection()
                Section { Text("Settings travel with your progress, so the Mac game uses them too.").font(.footnote).foregroundStyle(.secondary) }
            } else if let error = keeper.error {
                Text(error).foregroundStyle(Theme.cinnabar)
            } else {
                ProgressView()
            }
        }
        .navigationTitle("设置 Settings")
        .task { await keeper.load { try await engine.settings() } }
    }

    private func save(_ n: AppSettings) {
        keeper.change(n) { try await engine.saveSettings($0) }
    }
}
