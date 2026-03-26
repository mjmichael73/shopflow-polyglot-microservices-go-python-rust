use std::path::Path;

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let (proto_file, include_dir) = if Path::new("../proto/inventory.proto").exists() {
        ("../proto/inventory.proto", "../proto")
    } else {
        ("proto/inventory.proto", "proto")
    };

    tonic_build::configure()
        .build_server(true)
        .build_client(false)
        .out_dir("src/proto")
        .compile_protos(&[proto_file], &[include_dir])?;
    Ok(())
}
