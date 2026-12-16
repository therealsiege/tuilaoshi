import AVFoundation

/// Short cues for game events, the same seven the Mac plays
/// (internal/audio/sfx.go). The Mac borrows its system sounds; the phone
/// has none it may use, so each cue is a few bell or gong notes on the
/// pentatonic scale, synthesised once when first played. The app carries
/// no audio files. Silent when cues are off; like other game sounds they
/// mix with the learner's music and follow the silent switch.
enum Cue: CaseIterable {
    case right, wrong, victory, defeat, encounter, levelUp, coins

    @MainActor func play() {
        guard SoundSettings.cues else { return }
        CuePlayer.play(self)
    }

    /// A struck note: when it starts, its pitch, how long it rings and how loud.
    struct Note: Equatable {
        let at: Double
        let hz: Double
        let ring: Double
        var gain = 1.0
        var gong = false
    }

    /// The cue's notes, on C major's pentatonic (宫商角徵羽: C D E G A).
    var notes: [Note] {
        switch self {
        case .right: // two notes up, light
            [Note(at: 0, hz: 659.3, ring: 0.25, gain: 0.7), Note(at: 0.07, hz: 880.0, ring: 0.45, gain: 0.8)]
        case .wrong: // two low notes falling, soft
            [Note(at: 0, hz: 293.7, ring: 0.3, gain: 0.6), Note(at: 0.12, hz: 220.0, ring: 0.45, gain: 0.6)]
        case .coins: // coins clinking
            [Note(at: 0, hz: 1568.0, ring: 0.12, gain: 0.5), Note(at: 0.06, hz: 1760.0, ring: 0.12, gain: 0.5),
             Note(at: 0.12, hz: 2093.0, ring: 0.3, gain: 0.55)]
        case .victory: // the scale climbing to a held top note
            [523.3, 587.3, 659.3, 784.0, 880.0].enumerated().map { Note(at: Double($0.offset) * 0.09, hz: $0.element, ring: 0.3, gain: 0.6) }
                + [Note(at: 0.45, hz: 1046.5, ring: 1.0, gain: 0.8)]
        case .defeat: // falling slowly, low
            [440.0, 392.0, 329.6, 293.7].enumerated().map { Note(at: Double($0.offset) * 0.22, hz: $0.element, ring: 0.6, gain: 0.55) }
        case .encounter: // a gong
            [Note(at: 0, hz: 110.0, ring: 1.4, gain: 1.0, gong: true)]
        case .levelUp: // a chord struck, then the octave over it
            [523.3, 659.3, 784.0].map { Note(at: 0, hz: $0, ring: 1.0, gain: 0.45) }
                + [Note(at: 0.25, hz: 1046.5, ring: 1.1, gain: 0.7)]
        }
    }

    static let sampleRate = 44_100.0

    /// The cue as samples in -1…1.
    var samples: [Float] {
        let ns = notes
        let length = ns.map { $0.at + $0.ring }.max() ?? 0
        var out = [Float](repeating: 0, count: Int(length * Self.sampleRate) + 1)
        for n in ns { Self.strike(n, into: &out) }
        let peak = out.map(abs).max() ?? 0
        let scale: Float = peak > 0 ? 0.8 / peak : 0
        return out.map { $0 * scale }
    }

    /// Adds a note: a bell's partials, or a gong's out-of-tune ones, each
    /// dying away; a few milliseconds of attack keep it from clicking.
    private static func strike(_ n: Note, into out: inout [Float]) {
        let partials: [(ratio: Double, gain: Double)] = n.gong
            ? [(1, 1), (1.47, 0.6), (2.09, 0.45), (2.76, 0.3), (3.53, 0.2)]
            : [(1, 1), (2, 0.35), (3, 0.12), (4.2, 0.06)]
        let start = Int(n.at * sampleRate)
        let count = Int(n.ring * sampleRate)
        for i in 0..<count where start + i < out.count {
            let t = Double(i) / sampleRate
            let attack = min(1, t / 0.004)
            var v = 0.0
            for p in partials {
                // Higher partials die away sooner.
                v += p.gain * sin(2 * .pi * n.hz * p.ratio * t) * exp(-t * 4 * p.ratio.squareRoot() / n.ring)
            }
            out[start + i] += Float(v * attack * n.gain)
        }
    }

    /// The cue as a 16-bit mono WAV file.
    var wav: Data {
        let pcm = samples.map { Int16(max(-1, min(1, $0)) * Float(Int16.max)) }
        var d = Data()
        func u32(_ v: UInt32) { withUnsafeBytes(of: v.littleEndian) { d.append(contentsOf: $0) } }
        func u16(_ v: UInt16) { withUnsafeBytes(of: v.littleEndian) { d.append(contentsOf: $0) } }
        let bytes = UInt32(pcm.count * 2)
        d.append(contentsOf: Array("RIFF".utf8)); u32(36 + bytes)
        d.append(contentsOf: Array("WAVEfmt ".utf8)); u32(16); u16(1); u16(1)
        u32(UInt32(Self.sampleRate)); u32(UInt32(Self.sampleRate) * 2); u16(2); u16(16)
        d.append(contentsOf: Array("data".utf8)); u32(bytes)
        pcm.forEach { u16(UInt16(bitPattern: $0)) }
        return d
    }
}

/// Plays cues, each made the first time it sounds and kept.
@MainActor
enum CuePlayer {
    private static var players: [Cue: AVAudioPlayer] = [:]
    private static var ready = false

    static func play(_ cue: Cue) {
        if !ready {
            // Mix with the learner's music, and stay quiet on silent. A
            // session already set (episode playback, shadowing) is kept.
            let session = AVAudioSession.sharedInstance()
            if session.category == .soloAmbient { try? session.setCategory(.ambient) }
            ready = true
        }
        if players[cue] == nil { players[cue] = try? AVAudioPlayer(data: cue.wav) }
        guard let p = players[cue] else { return }
        p.currentTime = 0
        p.play()
    }
}
