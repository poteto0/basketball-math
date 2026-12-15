{
  description = "basketball-math: mathematical models of basketball";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { nixpkgs, ... }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ];
      forAll = f: nixpkgs.lib.genAttrs systems (s: f nixpkgs.legacyPackages.${s});
    in {
      devShells = forAll (pkgs: {
        default = pkgs.mkShell {
          packages = with pkgs; [ go_1_26 gopls gotools uv python314 ];
          shellHook = ''
            export UV_PYTHON=${pkgs.python314}/bin/python3
            export UV_PYTHON_DOWNLOADS=never
          '';
        };
      });
    };
}
