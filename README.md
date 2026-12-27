# Shorty

# Temp
- 의존성 신규 버전 체크: go list -u -m -f '{{if and (not .Indirect) .Update}}{{.Path}}: {{.Version}} -> {{.Update.Version}}{{end}}' all
- 보안 취약점 체크: go run golang.org/x/vuln/cmd/govulncheck@latest ./...
- sh 파일엔 chmod +x ./dev-web.sh
- go run -race ./cmd/web 테스트만 우선 할까?