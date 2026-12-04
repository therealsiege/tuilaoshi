import Foundation

/// The UI tests' launch arguments (-fresh-progress, -reach-stage N, -at-lair,
/// -force-encounter, -forge-sample, -open-tribulation, -signed-out, -quiet,
/// -stub-server URL, -test-token T). They act in Debug builds only: a
/// release build ignores them all, so none can delete or rewrite progress
/// on a learner's phone.
enum TestHooks {
    /// Whether flag was given, in a Debug build.
    nonisolated static func has(_ flag: String, in arguments: [String] = ProcessInfo.processInfo.arguments) -> Bool {
        #if DEBUG
        return arguments.contains(flag)
        #else
        return false
        #endif
    }

    /// The value after name, in a Debug build.
    nonisolated static func value(_ name: String, in arguments: [String] = ProcessInfo.processInfo.arguments) -> String? {
        #if DEBUG
        if let i = arguments.firstIndex(of: name), i + 1 < arguments.count { return arguments[i + 1] }
        #endif
        return nil
    }
}
