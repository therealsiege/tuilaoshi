import SwiftUI

/// The app's entry point: it opens the journey from the bundled wiki and
/// starts in the playable chapter when the build carries one, else at camp,
/// the hub every other screen is reached from.
@main
struct TuiLaoShiApp: App {
    @UIApplicationDelegateAdaptor private var orientation: Orientation
    @State private var inChapter = PlayableChapter.opensFirst
    @State private var engine = Engine()
    @State private var account = Account()
    @Environment(\.scenePhase) private var phase

    var body: some Scene {
        WindowGroup {
            Group {
                if inChapter, let folder = PlayableChapter.folder {
                    PlayableChapterView(folder: folder) { inChapter = false }
                } else {
                    NavigationStack {
                        if ProcessInfo.processInfo.arguments.contains("-cut-off-sample") {
                            CutOffSample()
                        } else {
                            CampView(playChapter: PlayableChapter.folder == nil ? nil : { inChapter = true })
                        }
                    }
                }
            }
            .environment(engine)
            .environment(account)
            .tint(Theme.cinnabar)
            .task { await engine.open() }
            .onChange(of: phase) { _, now in
                // Write progress out for the Mac whenever the app is put away.
                if now == .background { Task { await engine.syncNow() } }
            }
        }
    }
}
