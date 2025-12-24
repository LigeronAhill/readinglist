# https://just.systems

set windows-shell := ["pwsh.exe", "-NoLogo", "-Command"]
set quiet := true
set dotenv-load := true

default:
    just --list

run: gen tailwind
    go run cmd/server/main.go

gen:
    go tool templ generate

tailwind:
    npx @tailwindcss/cli -i ./input.css -o ./static/styles/main.css --watch

install:
    go get -tool github.com/a-h/templ/cmd/templ@latest
    go get github.com/a-h/templ

watch:
    go tool templ generate --watch --proxy="http://localhost:3000" --cmd="go run cmd/server/main.go"
