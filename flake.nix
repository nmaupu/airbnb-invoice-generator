{
  description = "airbnb-invoice-generator nix flake";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = {
    self,
    nixpkgs,
    flake-utils,
  }:
    flake-utils.lib.eachDefaultSystem (system: let
      pkgs = nixpkgs.legacyPackages.${system};
    in {
      packages.default = pkgs.buildGoModule {
        pname = "airbnb-invoice-generator";
        version = "1.0.0";
        src = ./.;

        vendorHash = "sha256-b95hdSHANZ/8v/nmQ9RX5sIkP49KnJVg8tfI1YXYJ5E=";
      };

      apps.default = {
        type = "app";
        program = "${self.packages.${system}.default}/bin/airbnb-invoice-generator";
      };

      # Development environment (`nix develop`)
      devShells.default = pkgs.mkShell {
        buildInputs = with pkgs; [
          go
          gopls
          golangci-lint
          delve
        ];
      };
    });
}
