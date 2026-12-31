# The Odyssey web app as a Nix package (the static build), and as a small container image that serves it
# with nginx. The API address is baked into the build, so a build without apiUrl fails. Pass it with
# `API_URL=https://api.example.com nix build --impure .#frontend-image` (see `task build-image-frontend`).
{
    pkgs,
    system,
    apiUrl,
}: let
    inherit (pkgs) lib;

    # The files the build reads: the Bun workspace at the repo root, the app and Mochi, its UI library.
    # Everything else in frontend/ (the Tauri shell, the nginx config) does not change the build, so
    # changing it does not rebuild the app.
    src = lib.fileset.toSource {
        root = ../.;
        fileset = lib.fileset.unions [
            ../package.json
            ../bun.lock
            ../bunfig.toml
            ../frontend/src
            ../frontend/static
            ../frontend/package.json
            ../frontend/tsconfig.json
            ../frontend/vite.config.ts
            ../mochi/src
            ../mochi/package.json
        ];
    };

    # Nix builds have no network, so the dependencies come from a fixed-output derivation, which may use
    # the network and is checked against this hash. It differs per system, because bun installs the native
    # packages of the system it runs on. Update it when bun.lock changes: set it to pkgs.lib.fakeHash,
    # build, and copy the hash from the error.
    nodeModulesHash =
        {
            x86_64-linux = "sha256-iMbzKDy0HJ0NpxIRJRNxxTRzQWzHQxsN4VS0croxWso=";
        }.${
            system
        } or lib.fakeHash;

    nodeModules = pkgs.stdenvNoCC.mkDerivation {
        pname = "odyssey-frontend-node-modules";
        version = "dev";
        inherit src;
        nativeBuildInputs = [pkgs.bun];
        dontConfigure = true;
        dontFixup = true;
        buildPhase = ''
            export HOME=$TMPDIR
            bun install --frozen-lockfile --ignore-scripts --no-progress
        '';
        # Bun links each workspace's packages from the store in the root node_modules, with relative
        # links, so the three folders are kept together in the same layout.
        installPhase = ''
            mkdir $out
            cp -r node_modules $out/root
            cp -r frontend/node_modules $out/frontend
            cp -r mochi/node_modules $out/mochi
        '';
        outputHashMode = "recursive";
        outputHashAlgo = "sha256";
        outputHash = nodeModulesHash;
    };

    package = pkgs.stdenvNoCC.mkDerivation {
        pname = "odyssey-frontend";
        version = "dev";
        inherit src;
        # Node is only the interpreter that patchShebangs writes into the tools' scripts, because the sandbox
        # has no /usr/bin/env. `bun --bun` runs them on bun.
        nativeBuildInputs = [pkgs.bun pkgs.nodejs];
        dontConfigure = true;
        env.VITE_API_URL = apiUrl;
        buildPhase = ''
            test -n "$VITE_API_URL" || { echo "Set API_URL to the address of the API, and build with --impure." >&2; exit 1; }
            export HOME=$TMPDIR
            cp -r ${nodeModules}/root node_modules
            cp -r ${nodeModules}/frontend frontend/node_modules
            cp -r ${nodeModules}/mochi mochi/node_modules
            chmod -R u+w node_modules frontend/node_modules mochi/node_modules
            patchShebangs node_modules
            cd frontend
            bun --bun run build
        '';
        installPhase = ''
            cp -r build $out
        '';
    };

    # nginx runs as a normal user, so it writes its pid and temp files to /tmp and logs to the console.
    nginxConf = pkgs.writeText "nginx.conf" ''
        daemon off;
        pid /tmp/nginx.pid;
        error_log /dev/stderr;
        events {}
        http {
            include ${pkgs.nginx}/conf/mime.types;
            access_log /dev/stdout;
            client_body_temp_path /tmp/client_body;
            proxy_temp_path /tmp/proxy;
            fastcgi_temp_path /tmp/fastcgi;
            uwsgi_temp_path /tmp/uwsgi;
            scgi_temp_path /tmp/scgi;
            include ${../frontend/nginx.conf};
        }
    '';

    # The numeric id of an unprivileged user. The image has no /etc/passwd, so it is not looked up.
    nonroot = "65532:65532";
in {
    inherit package;

    image = pkgs.dockerTools.buildLayeredImage {
        name = "odyssey-frontend";
        tag = "latest";
        contents = [pkgs.cacert];

        # nginx.conf serves /usr/share/nginx/html.
        extraCommands = ''
            mkdir -p usr/share/nginx
            ln -s ${package} usr/share/nginx/html
        '';
        fakeRootCommands = ''
            mkdir -m 1777 tmp
        '';

        config = {
            Entrypoint = ["${pkgs.nginx}/bin/nginx" "-p" "/tmp" "-e" "/dev/stderr" "-c" "${nginxConf}"];
            ExposedPorts."8080/tcp" = {};
            User = nonroot;
        };
    };
}
