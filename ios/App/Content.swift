import Foundation
import SwiftUI
import TuiLaoShiCore

/// The course content (lessons, dialogues, words, grammar, audio) comes
/// from the game's server for a signed-in, allow-listed account, into
/// Application Support/content; the engine reads it there over the copy
/// bundled in the app, which is used until a download is whole.
enum ContentState: Equatable {
    case idle
    case downloading(done: Int, total: Int)
    case upToDate(Date, fetched: Int)
    case failed(String)

    var isDownloading: Bool {
        if case .downloading = self { return true }
        return false
    }
}

/// Hears the engine's download progress, off the main thread.
final class ContentListener: NSObject, MobileContentProgressProtocol, @unchecked Sendable {
    private let report: @Sendable (Int, Int) -> Void
    init(_ report: @escaping @Sendable (Int, Int) -> Void) { self.report = report }
    func progress(_ done: Int, total: Int) { report(done, total) }
}

extension Engine {
    /// Fetches the course files changed on the server since last time.
    /// Signed out or offline, the course already on this iPhone is used.
    func downloadContent() async {
        guard let handle else { return }
        let server = Account.server
        guard !server.isEmpty else { return }
        guard let token = Account.storedToken() else {
            content = .failed("Signed out: sign in (Settings) to download the course")
            return
        }
        if case .downloading = content { return }
        content = .downloading(done: 0, total: 0)
        let listener = ContentListener { done, total in
            Task { @MainActor [weak self] in
                guard let self, case .downloading = self.content else { return }
                self.content = .downloading(done: done, total: total)
            }
        }
        do {
            let json = try await Task.detached { () throws -> String in
                var e: NSError?
                let out = handle.core.downloadContent(server, token: token, progress: listener, error: &e)
                if let e { throw e }
                return out
            }.value
            struct Result: Decodable { let downloaded: Int }
            let r = try JSONDecoder().decode(Result.self, from: Data(json.utf8))
            Self.keepOutOfBackups()
            content = .upToDate(.now, fetched: r.downloaded)
            if r.downloaded > 0 { await refresh() }
        } catch {
            content = .failed(error.localizedDescription)
        }
    }

    /// Whether a whole download is on this iPhone; the app itself carries no course.
    var hasDownloadedContent: Bool { handle?.core.hasDownloadedContent() ?? false }

    /// The downloaded course can be fetched again, so it stays out of iCloud backups.
    nonisolated static func keepOutOfBackups() {
        for name in ["content", "content.partial"] {
            var url = URL.applicationSupportDirectory.appending(path: name)
            var values = URLResourceValues()
            values.isExcludedFromBackup = true
            try? url.setResourceValues(values)
        }
    }

    /// One line on where the course comes from, and the download's progress.
    var contentLine: String {
        let reading = hasDownloadedContent ? " Reading the downloaded course." : ""
        switch content {
        case .idle: return hasDownloadedContent ? "Reading the downloaded course." : "No course on this iPhone yet: Download the course."
        case .downloading(let done, let total):
            return total == 0 ? "Checking the server for course updates…" : "Downloading the course: \(done) of \(total) files…"
        case .upToDate(let at, let fetched):
            let what = fetched == 0 ? "up to date" : "updated (\(fetched) file\(fetched == 1 ? "" : "s"))"
            return "Course \(what) \(at.formatted(.relative(presentation: .named)))."
        case .failed(let why):
            let said = why.hasSuffix(".") ? String(why.dropLast()) : why
            return "\(said.prefix(1).uppercased())\(said.dropFirst()).\(reading)"
        }
    }
}

/// The course download's state, with a bar while it runs.
struct ContentStatus: View {
    @Environment(Engine.self) private var engine

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            if case .downloading(let done, let total) = engine.content, total > 0 {
                ProgressView(value: Double(done), total: Double(total))
            }
            Text(engine.contentLine).font(.footnote).foregroundStyle(.secondary)
        }
        .accessibilityIdentifier("content-status")
    }
}
