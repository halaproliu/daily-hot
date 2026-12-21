// swift-tools-version: 5.9
import PackageDescription

let package = Package(
    name: "HotspotsCore",
    platforms: [.iOS(.v16), .macOS(.v13)],
    products: [.library(name: "HotspotsCore", targets: ["HotspotsCore"])],
    targets: [
        .target(name: "HotspotsCore"),
        .testTarget(name: "HotspotsCoreTests", dependencies: ["HotspotsCore"]),
    ]
)
