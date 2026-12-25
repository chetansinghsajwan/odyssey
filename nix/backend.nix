# The Odyssey API as a Nix package, and as a small static container image built from it. The image holds
# only the server and the CA certificates. Migrations run from outside, with goose (see README.md).
{pkgs}: let
    package = pkgs.buildGoModule {
        pname = "odyssey-backend";
        version = "dev";
        src = ../backend;
        subPackages = ["cmd/odyssey"];

        # Update this when go.mod or go.sum change: set it to pkgs.lib.fakeHash, build, and copy the hash
        # from the error.
        vendorHash = "sha256-IGytLRx30q7gE773MeMmdps456eee2y7BrAdpuhBDD4=";

        env.CGO_ENABLED = "0";
        ldflags = ["-s" "-w"];

        # The tests need a migrated Postgres. `task test-backend` runs them.
        doCheck = false;
    };

    # The numeric id of the distroless "nonroot" user. The image has no /etc/passwd, so it is not looked up.
    nonroot = "65532:65532";
in {
    inherit package;

    image = pkgs.dockerTools.buildLayeredImage {
        name = "odyssey-backend";
        tag = "latest";
        contents = [pkgs.cacert];

        # Receipts are files in RECEIPTS_DIR unless RECEIPTS_BUCKET is set. Mount a persistent volume
        # there in production, or use the bucket.
        fakeRootCommands = ''
            mkdir receipts
            chown ${nonroot} receipts
        '';

        config = {
            Entrypoint = ["${package}/bin/odyssey"];
            Env = ["RECEIPTS_DIR=/receipts"];
            ExposedPorts."8080/tcp" = {};
            User = nonroot;
        };
    };
}
