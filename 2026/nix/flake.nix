{
  description = "Go Nix flake";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      system = "x86_64-linux";
      pkgs = import nixpkgs { inherit system; };
    in
    {
      devShells.${system} = {
        go = pkgs.mkShell {
          packages = with pkgs; [
            go
            golangci-lint
            golangci-lint-langserver
            goperf
            gopls
          ];
          shellHook =
            let
              red = ''\e[0;31m'';
              reset = ''\e[0m'';
            in
            ''
              echo -e "${red}\
              >> go version: ${pkgs.go.version}
              >> golangci-lint version: ${pkgs.golangci-lint.version}
              >> golangci-lint-langserver version: ${pkgs.golangci-lint-langserver.version}
              >> benchstat version: ${pkgs.goperf.version}
              >> gopls version: ${pkgs.gopls.version}
              ${reset}"'';
        };
      };
    };
}
