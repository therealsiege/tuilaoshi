import SwiftUI

/// What a screen shows when its data couldn't be loaded from the engine:
/// what went wrong, and a way to try again, rather than a spinner that
/// never stops.
struct LoadFailed: View {
    let what: String
    let message: String
    let retry: () async -> Void

    var body: some View {
        ContentUnavailableView {
            Label("\(what) didn't load", systemImage: "exclamationmark.triangle")
        } description: {
            Text(message)
        } actions: {
            Button("Try again") { Task { await retry() } }
                .buttonStyle(.bordered)
                .accessibilityIdentifier("load.retry")
        }
        .accessibilityIdentifier("load.failed")
    }
}

/// What a panel shows beside (or in place of) what it held when a refresh
/// failed: what went wrong, and a way to try again.
struct LoadNote: View {
    let what: String
    let message: String
    let retry: () async -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text("\(what) didn't load. \(message)")
                .font(.footnote).foregroundStyle(Theme.cinnabar)
                .accessibilityIdentifier("note.failed")
            Button("Try again") { Task { await retry() } }.font(.footnote)
                .accessibilityIdentifier("note.retry")
        }
    }
}

/// Reads a UI test makes fail, by the type they return
/// (-fail-load ProgressReport,SpiderWeb), in Debug builds only. Type@n
/// lets the first n-1 reads of that type through and fails the rest
/// (ShrineShelf@2: the shrine opens, then a purchase fails).
enum LoadHooks {
    private static let named: [String] = {
        #if DEBUG
        let args = ProcessInfo.processInfo.arguments
        if let i = args.firstIndex(of: "-fail-load"), i + 1 < args.count {
            return args[i + 1].split(separator: ",").map(String.init)
        }
        #endif
        return []
    }()

    static let failing: Set<String> = Set(named.filter { !$0.contains("@") })

    private static let failingFrom: [String: Int] = Dictionary(named.compactMap { n in
        let parts = n.split(separator: "@")
        guard parts.count == 2, let from = Int(parts[1]) else { return nil }
        return (String(parts[0]), from)
    }, uniquingKeysWith: min)

    @MainActor private static var reads: [String: Int] = [:]

    /// Whether this read of type should fail.
    @MainActor static func fails(_ type: String) -> Bool {
        if failing.contains(type) { return true }
        guard let from = failingFrom[type] else { return false }
        reads[type, default: 0] += 1
        return reads[type, default: 0] >= from
    }
}
