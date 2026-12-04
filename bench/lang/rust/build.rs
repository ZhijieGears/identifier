// protox compiles the proto in Rust, so no protoc has to be installed.
fn main() {
    println!("cargo:rerun-if-changed=../proto/identifier.proto");
    if std::env::var("CARGO_CFG_TARGET_ARCH").as_deref() == Ok("wasm32") {
        return;
    }
    let fds = protox::compile(["identifier.proto"], ["../proto"]).expect("compile proto");
    tonic_prost_build::configure().build_client(false).compile_fds(fds).expect("generate gRPC code");
}
