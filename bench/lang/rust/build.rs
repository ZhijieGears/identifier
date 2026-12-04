// Compiles ../proto with protox, a protobuf compiler in Rust, so no protoc is needed. The wasm32 build
// has no server and skips it.
fn main() {
    println!("cargo:rerun-if-changed=../proto/identifier.proto");
    if std::env::var("CARGO_CFG_TARGET_ARCH").as_deref() == Ok("wasm32") {
        return;
    }
    let fds = protox::compile(["identifier.proto"], ["../proto"]).expect("compile proto");
    tonic_prost_build::configure().build_client(false).compile_fds(fds).expect("generate gRPC code");
}
