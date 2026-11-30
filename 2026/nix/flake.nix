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
            gopls
            golangci-lint
            golangci-lint-langserver
          ];
          shellHook =
            let
              red = ''\e[0;31m'';
              reset = ''\e[0m'';
            in
            ''
              echo -e "${red}\
              >> go version: ${pkgs.go.version}
              >> gopls version: ${pkgs.gopls.version}
              >> golangci-lint version: ${pkgs.golangci-lint.version}
              >> golangci-lint-langserver version: ${pkgs.golangci-lint-langserver.version}
              ${reset}"'';
        };
      };
    };
}
