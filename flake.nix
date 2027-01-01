{
  description = "Automate tasks and build interactive CLIs";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      version = "0.0.0-1";
      systems = {
        x86_64-darwin = {
          target = "darwin_amd64";
          hash = "sha256-Db3jOiQEBx9/5JXZRVZbmpgmELpBOLEurHaVvIBrt5g=";
        };
        aarch64-darwin = {
          target = "darwin_arm64";
          hash = "sha256-DLqk3wpMvAjRSYRIo48zCiSpGRbytTEK48nLjZ0BB1M=";
        };
        x86_64-linux = {
          target = "linux_amd64";
          hash = "sha256-CmAWYHNr0X0i59ggd3vh1BnSlfLSQ+dQi30r9wwby5c=";
        };
        armv7l-linux = {
          target = "linux_arm";
          hash = "sha256-wuw5TLWj4JusdvHgOoC3l4RIe7swLltavksbqbqTBi4=";
        };
        aarch64-linux = {
          target = "linux_arm64";
          hash = "sha256-AapkNYj0cc0tUN10DllQgzwYIrL84PJ6653dOmp4KOQ=";
        };
        riscv64-linux = {
          target = "linux_riscv64";
          hash = "sha256-ivQkhcUMDBMRezUSqvUYAzKDU7xeBEv1Bm4GiRyZIb8=";
        };
      };
    in
    {
      packages = nixpkgs.lib.mapAttrs (
        system: spec:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          default = pkgs.stdenvNoCC.mkDerivation {
            pname = "rutina";
            inherit version;

            src = pkgs.fetchurl {
              url = "https://github.com/gorutina/rutina/releases/download/v${version}/rutina_${version}_${spec.target}.tar.gz";
              inherit (spec) hash;
            };

            sourceRoot = ".";
            dontConfigure = true;
            dontBuild = true;

            installPhase = ''
              runHook preInstall
              install -Dm755 rutina "$out/bin/rutina"
              install -Dm644 completions/rutina.bash "$out/share/bash-completion/completions/rutina"
              install -Dm644 completions/rutina.fish "$out/share/fish/vendor_completions.d/rutina.fish"
              install -Dm644 completions/rutina.zsh "$out/share/zsh/site-functions/_rutina"
              install -Dm644 manpages/rutina.1.gz "$out/share/man/man1/rutina.1.gz"
              install -Dm644 LICENSE "$out/share/doc/rutina/copyright"
              runHook postInstall
            '';

            meta = {
              description = "Automate tasks and build interactive CLIs";
              homepage = "https://getrutina.vercel.app";
              license = pkgs.lib.licenses.mpl20;
              mainProgram = "rutina";
              platforms = [ system ];
              sourceProvenance = with pkgs.lib.sourceTypes; [ binaryNativeCode ];
            };
          };
        }
      ) systems;

      apps = nixpkgs.lib.mapAttrs (system: packages: {
        default = {
          type = "app";
          program = "${packages.default}/bin/rutina";
        };
      }) self.packages;
    };
}
