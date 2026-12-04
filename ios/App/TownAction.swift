import SwiftUI

/// One thing at a time in a town: a tap while another is under way is
/// dropped rather than sent twice, and what failed is kept to show.
@MainActor @Observable
final class TownAction {
    private(set) var busy = false
    private(set) var error: String?

    /// Does the work, unless something is already under way. What fails is
    /// kept as explain puts it, or in its own words.
    func run(explain: ((any Error) -> String)? = nil, _ work: @MainActor () async throws -> Void) async {
        guard !busy else { return }
        busy = true
        defer { busy = false }
        do {
            try await work()
            error = nil
        } catch {
            self.error = explain?(error) ?? error.localizedDescription
        }
    }
}

/// What went wrong with the last thing done, below what it was done on.
struct TownTrouble: View {
    let action: TownAction

    var body: some View {
        if let error = action.error {
            Text(error).foregroundStyle(Theme.cinnabar).accessibilityIdentifier("town.trouble")
        }
    }
}

/// A town screen before its content: loading, or why it didn't and a way
/// to try again.
struct TownLoading: View {
    let action: TownAction
    let load: () async -> Void

    var body: some View {
        if action.error != nil, !action.busy {
            TownTrouble(action: action)
            Button("Try again") { Task { await load() } }.accessibilityIdentifier("town.retry")
        } else {
            ProgressView()
        }
    }
}
