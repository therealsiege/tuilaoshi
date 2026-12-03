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
