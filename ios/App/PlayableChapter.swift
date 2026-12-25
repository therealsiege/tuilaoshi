import SwiftUI
import UniformTypeIdentifiers
import WebKit

/// The playable 3D chapter: a web page (three.js) carried whole inside the
/// app, so it plays with no connection. Its files are not in the repo;
/// scripts/ios-chapter.sh puts them in ios/chapter before a build, and
/// without them the app opens at camp as it always did.
enum PlayableChapter {
    static let folder: URL? = {
        guard let dir = Bundle.main.resourceURL?.appending(path: "chapter", directoryHint: .isDirectory),
              FileManager.default.fileExists(atPath: dir.appending(path: "index.html").path) else { return nil }
        return dir
    }()

    /// The UI tests launch with -quiet and start at camp.
    static var opensFirst: Bool {
        folder != nil && !ProcessInfo.processInfo.arguments.contains("-quiet")
    }
}

/// The chapter, full screen. `leave` goes to camp.
struct PlayableChapterView: View {
    let folder: URL
    let leave: () -> Void

    var body: some View {
        ChapterPage(folder: folder, leave: leave)
            .ignoresSafeArea()
            .background(Color(red: 0.90, green: 0.94, blue: 0.93))
            .statusBarHidden()
            .persistentSystemOverlays(.hidden)
            .onAppear {
                Orientation.unlock()
                UIApplication.shared.isIdleTimerDisabled = true
            }
            .onDisappear {
                Orientation.lock()
                UIApplication.shared.isIdleTimerDisabled = false
            }
    }
}

private struct ChapterPage: UIViewRepresentable {
    let folder: URL
    let leave: () -> Void

    func makeCoordinator() -> Coordinator { Coordinator(leave: leave) }

    func makeUIView(context: Context) -> WKWebView {
        let config = WKWebViewConfiguration()
        config.setURLSchemeHandler(ChapterFiles(folder: folder), forURLScheme: ChapterFiles.scheme)
        config.allowsInlineMediaPlayback = true
        config.mediaTypesRequiringUserActionForPlayback = []
        config.userContentController.add(context.coordinator, name: "chapter")
        config.userContentController.addUserScript(
            WKUserScript(source: Self.buttons, injectionTime: .atDocumentEnd, forMainFrameOnly: true))

        let web = WKWebView(frame: .zero, configuration: config)
        web.navigationDelegate = context.coordinator
        web.isOpaque = false
        web.backgroundColor = .clear
        web.scrollView.isScrollEnabled = false
        web.scrollView.contentInsetAdjustmentBehavior = .never
        web.allowsLinkPreview = false
        web.load(URLRequest(url: ChapterFiles.start))
        return web
    }

    func updateUIView(_ web: WKWebView, context: Context) { context.coordinator.leave = leave }

    static func dismantleUIView(_ web: WKWebView, coordinator: Coordinator) {
        web.stopLoading()
        web.configuration.userContentController.removeAllScriptMessageHandlers()
        web.loadHTMLString("", baseURL: nil) // stops the music
    }

    /// The app's own two buttons: Study on the title screen, and a small
    /// house during play that goes back to the title (the page keeps its
    /// place after each part).
    static let buttons = """
    (() => {
      const start = document.querySelector('#start'), snd = document.querySelector('#snd');
      if (!start) return;
      const css = 'position:fixed;right:max(12px,env(safe-area-inset-right));z-index:5;display:grid;place-items:center;';
      const make = (parent, html, label, style, act) => {
        const b = document.createElement('button');
        b.className = 'card'; b.innerHTML = html; b.setAttribute('aria-label', label);
        b.style.cssText = css + style; b.onclick = act; parent.append(b); return b;
      };
      const study = make(start, '<span><span class="zh">营地</span> Study</span>', 'Study',
        'top:max(12px,env(safe-area-inset-top));height:52px;padding:0 18px;font-weight:700',
        () => webkit.messageHandlers.chapter.postMessage('leave'));
      const home = make(document.body, '<svg viewBox="0 0 28 28" width="28" fill="none" stroke="#3f4a4f" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M4 14L14 5l10 9"/><path d="M7 12v11h14V12" fill="#cfe3dd"/></svg>',
        'Back to the title', 'top:calc(max(12px,env(safe-area-inset-top)) + 62px);width:52px;height:52px',
        () => location.reload());
      // On an upright iPhone the corner belongs to the title, so Study goes
      // under the two ways to play.
      const narrow = matchMedia('(max-width:600px)');
      const place = () => {
        study.style.position = narrow.matches ? 'static' : 'fixed';
        study.style.marginTop = narrow.matches ? '12px' : '';
      };
      narrow.addEventListener('change', place);
      place();
      // Only on a change: setting it again would wake the observer forever.
      const hide = (b, on) => { if (b.hidden !== on) b.hidden = on; };
      const show = () => {
        const title = !start.hidden && !start.classList.contains('off');
        hide(study, !title);
        hide(home, title || !snd || snd.hidden || document.body.classList.contains('film'));
      };
      new MutationObserver(show).observe(document.body, {subtree: true, attributes: true, attributeFilter: ['hidden', 'class']});
      show();
    })();
    """

    final class Coordinator: NSObject, WKScriptMessageHandler, WKNavigationDelegate {
        var leave: () -> Void
        init(leave: @escaping () -> Void) { self.leave = leave }

        func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage) {
            if message.body as? String == "leave" { leave() }
        }

        /// iOS ends the page's process when memory runs short; start it again.
        func webViewWebContentProcessDidTerminate(_ web: WKWebView) { web.reload() }
    }
}

/// Serves the chapter's files to its page. Modules and textures need a real
/// origin, which file:// pages lack, and video needs byte ranges.
final class ChapterFiles: NSObject, WKURLSchemeHandler {
    static let scheme = "tuilaoshi-chapter"
    static let start = URL(string: "\(scheme)://chapter/index.html")!

    private let folder: URL
    init(folder: URL) { self.folder = folder.standardizedFileURL }

    func webView(_ web: WKWebView, start task: any WKURLSchemeTask) {
        guard let url = task.request.url, let answer = answer(url, range: task.request.value(forHTTPHeaderField: "Range")) else {
            task.didFailWithError(URLError(.fileDoesNotExist))
            return
        }
        task.didReceive(answer.response)
        task.didReceive(answer.data)
        task.didFinish()
    }

    func webView(_ web: WKWebView, stop task: any WKURLSchemeTask) {}

    /// The file at `url`, or the part of it that `range` asks for. Nil when
    /// there is no such file in the chapter's folder.
    func answer(_ url: URL, range: String?) -> (response: HTTPURLResponse, data: Data)? {
        let file = folder.appending(path: url.path).standardizedFileURL
        guard file.path.hasPrefix(folder.path + "/"),
              let whole = try? Data(contentsOf: file, options: .mappedIfSafe) else { return nil }
        var headers = [
            "Content-Type": UTType(filenameExtension: file.pathExtension)?.preferredMIMEType ?? "application/octet-stream",
            "Accept-Ranges": "bytes",
            "Cache-Control": "no-cache",
        ]
        var status = 200
        var data = whole
        if let range, let part = Self.bytes(range, of: whole.count) {
            status = 206
            data = whole.subdata(in: part)
            headers["Content-Range"] = "bytes \(part.lowerBound)-\(part.upperBound - 1)/\(whole.count)"
        }
        headers["Content-Length"] = String(data.count)
        guard let response = HTTPURLResponse(url: url, statusCode: status, httpVersion: "HTTP/1.1", headerFields: headers) else { return nil }
        return (response, data)
    }

    /// "bytes=0-1", "bytes=100-" or "bytes=-50" as a range of a file.
    static func bytes(_ header: String, of count: Int) -> Range<Int>? {
        guard count > 0, header.hasPrefix("bytes=") else { return nil }
        let ends = header.dropFirst(6).split(separator: "-", omittingEmptySubsequences: false)
        guard ends.count == 2 else { return nil }
        if ends[0].isEmpty {
            guard let last = Int(ends[1]), last > 0 else { return nil }
            return max(0, count - last)..<count
        }
        guard let from = Int(ends[0]), from < count else { return nil }
        guard !ends[1].isEmpty else { return from..<count }
        guard let to = Int(ends[1]), to >= from else { return nil }
        return from..<min(count, to + 1)
    }
}

/// The study screens are laid out for an upright iPhone; the chapter turns
/// any way, and an iPad always does.
@MainActor
final class Orientation: NSObject, UIApplicationDelegate {
    private static var turns = false

    func application(_ application: UIApplication, supportedInterfaceOrientationsFor window: UIWindow?) -> UIInterfaceOrientationMask {
        if UIDevice.current.userInterfaceIdiom == .pad { return .all }
        return Self.turns ? .allButUpsideDown : .portrait
    }

    static func unlock() { set(true) }
    static func lock() { set(false) }

    private static func set(_ on: Bool) {
        turns = on
        for case let scene as UIWindowScene in UIApplication.shared.connectedScenes {
            for window in scene.windows { window.rootViewController?.setNeedsUpdateOfSupportedInterfaceOrientations() }
        }
    }
}
