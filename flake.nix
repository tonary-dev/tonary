{
  description = "Tonary: self-hosted music library, discovery and playback";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      forAllSystems =
        f:
        nixpkgs.lib.genAttrs [ "x86_64-linux" "aarch64-linux" ] (
          system: f nixpkgs.legacyPackages.${system}
        );
    in
    {
      # Every tool the repository's scripts run comes from here, so CI and local runs agree.
      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          packages = [
            pkgs.buf
            pkgs.ffmpeg-headless
            pkgs.flac
            pkgs.go
            pkgs.gopls
            pkgs.lychee
            pkgs.nixfmt
            pkgs.nodejs
            pkgs.postgresql_18
            pkgs.protoc-gen-connect-go
            pkgs.protoc-gen-go
          ];
        };
      });

      formatter = forAllSystems (pkgs: pkgs.nixfmt);
    };
}
