{
  description = "inter-face: Multiplayer SSH Battleship";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        packages.default = pkgs.buildGoModule {
          pname = "battleship-cli";
          version = "0.1.0";
          src = ./.;
          vendorHash = "sha256-ponqu7FsGnN0FcS8bJwZpSiySL2RUaLweYz/k8t7p4I=";
          ldflags = [ "-s" "-w" ];
          postInstall = ''
            mv $out/bin/inter-face $out/bin/battleship
          '';
          meta = {
            description = "Multiplayer Battleship over SSH";
            mainProgram = "battleship";
          };
        };

        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            gotools
            gopls
            golangci-lint
            delve
          ];
        };
      });
}
