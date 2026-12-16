import XCTest
import TuiLaoShiCore
@testable import TuiLaoShi

/// The course content the phone downloads: read from Application Support
/// over the bundle's copy, and a failed download says why and keeps the
/// course already there. Synthetic pages only, never the real course.
final class CourseContentTests: XCTestCase {
    private func openCore() throws -> (MobileCore, URL) {
        let wiki = try XCTUnwrap(Bundle(for: CourseContentTests.self).url(forResource: "Fixture", withExtension: nil))
        let progress = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: progress, withIntermediateDirectories: true)
        var error: NSError?
        let core = try XCTUnwrap(MobileOpen(wiki.path, progress.path, &error), "\(String(describing: error))")
        return (core, progress)
    }

    func testADownloadedCourseIsReadOverTheBundle() throws {
        let (core, progress) = try openCore()
        defer { try? core.close() }
        var due = 0
        try core.dueCount(&due)
        XCTAssertEqual(due, 1, "the fixture's one card")
        XCTAssertFalse(core.hasDownloadedContent())

        let page = progress.appending(path: "content/private/courses/test-course/characters/ren2.md")
        try FileManager.default.createDirectory(at: page.deletingLastPathComponent(), withIntermediateDirectories: true)
        let text = "---\ntype: character\nlevel: HSK1\nreview_interval: 1\nnext_review: 2020-01-02\n---\n\n# 人\n\n"
            + "- **Character**: 人\n- **Pinyin**: rén\n- **Meaning**: person\n"
        try text.write(to: page, atomically: true, encoding: .utf8)
        core.pagesChanged() // what DownloadContent says once its files are in

        XCTAssertTrue(core.hasDownloadedContent())
        try core.dueCount(&due)
        XCTAssertEqual(due, 2, "the downloaded page's card should be due beside the bundle's")
    }

    func testAFailedDownloadSaysWhyAndKeepsTheBundle() throws {
        let (core, _) = try openCore()
        defer { try? core.close() }
        let heard = ContentListener { _, _ in }
        for (server, token, want) in [("http://127.0.0.1:1", "a-token", "offline"), ("http://127.0.0.1:1", "", "signed out")] {
            var error: NSError?
            _ = core.downloadContent(server, token: token, progress: heard, error: &error)
            XCTAssertTrue(error?.localizedDescription.contains(want) ?? false, "\(String(describing: error)); want \(want)")
        }
        XCTAssertFalse(core.hasDownloadedContent(), "a failed first download must not hide the bundle's course")
    }
}
