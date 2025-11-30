{
  description = "Zig Nix flake";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      system = "x86_64-linux";
      pkgs = import nixpkgs { inherit system; };
    in
    {
      devShells.${system} =
        let
          red = ''\e[0;31m'';
          reset = ''\e[0m'';
        in
        {
          zig = pkgs.mkShell {
            packages = [ pkgs.zig ];
            shellHook = ''echo -e ">> ${red}zig version: $(zig version)${reset}"'';
          };
        };
    };
}
