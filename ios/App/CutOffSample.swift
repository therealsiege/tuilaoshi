import SwiftUI

/// A fixture for the UI tests' cut-off check (-cut-off-sample): a button
/// that fits, one squeezed until its label reads "…", and one hanging past
/// the screen's right edge. XCUI calls all three hittable.
struct CutOffSample: View {
    var body: some View {
        VStack(alignment: .leading, spacing: 40) {
            Button("Fits") {}.buttonStyle(.bordered)
                .accessibilityIdentifier("sample.fits")
            Button {} label: { Text("Squeezed until it truncates").lineLimit(1) }
                .buttonStyle(.bordered).frame(width: 120)
                .accessibilityIdentifier("sample.squeezed")
            Button("Past the edge") {}.buttonStyle(.bordered).fixedSize()
                .offset(x: 284)
                .accessibilityIdentifier("sample.offEdge")
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        .padding()
    }
}
