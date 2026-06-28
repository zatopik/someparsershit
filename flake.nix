{
  description = "Парсер che168.com на Go + chromedp";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = import nixpkgs {
          inherit system;
          config = { allowUnfree = true; }; # для google-chrome, если нужен
        };
      in
      {
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go                  # компилятор Go
            gopls                     # языковой сервер
            golangci-lint             # линтер
            delve                     # отладчик
            gofumpt                   # форматтер
            chromium                  # браузер для chromedp
          ];

          # Переменные, чтобы chromedp точно нашёл бинарник браузера
          CHROME_BIN = "${pkgs.chromium}/bin/chromium";
          CHROMIUM_BIN = "${pkgs.chromium}/bin/chromium";

          shellHook = ''
            echo "🐹 Go 1.22 + chromedp среда готова"
            echo "Chromium: $CHROMIUM_BIN"
            echo "Запуск парсера: go run ./cmd/main.go <URL>"
            # Для xvfb на headless-сервере можно выполнять xvfb-run go run ...
          '';
        };
      }
    );
}
