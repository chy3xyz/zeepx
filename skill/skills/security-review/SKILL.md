---
name: security-review
description: Use when reviewing code changes for security vulnerabilities, especially before merging PRs
---

# Security Review

## OWASP Top 10 Quick Check

1. **Injection**: SQL/OS/command injection? Always use parameterized queries. Never string-concat user input into commands.
2. **Auth**: Is authentication actually enforced on this endpoint? Is the JWT validated?
3. **Sensitive Data**: Passwords, tokens, keys in logs or error messages? In git history?
4. **XML/JSON**: XXE? Billion laughs? Schema validation?
5. **Access Control**: Can a lower-privilege user access this? Is tenant isolation enforced?
6. **Config**: Default credentials? Debug mode in production? Verbose errors?
7. **XSS**: User input rendered as HTML without escaping?
8. **Deserialization**: Unsafe deserialization of user-controlled data?
9. **Dependencies**: Known vulnerabilities in imported packages? (`go list -m -u all`, `npm audit`)
10. **Logging**: Are auth failures logged? Are PII/tokens filtered from logs?

## Code Review Checklist

### Input boundaries
- [ ] All user input validated before use
- [ ] File paths sanitized (no path traversal: `../../etc/passwd`)
- [ ] SQL uses parameterized queries (no string concatenation)
- [ ] Shell commands avoid user input or use proper escaping

### Secrets
- [ ] No hardcoded API keys, passwords, tokens
- [ ] `.env` files in `.gitignore`
- [ ] Config files with secrets excluded from version control

### Error handling
- [ ] Errors don't leak stack traces to users
- [ ] Auth errors don't reveal whether user exists
- [ ] Timeout/retry logic doesn't amplify DoS attacks

## For Go Specifically

- `text/template` for HTML = XSS risk; use `html/template`
- `os/exec` with user input → use `exec.Command` (not shell), validate args
- `database/sql` → always use `?` placeholders, never Sprintf
- `crypto/rand` for tokens, not `math/rand`
- `defer resp.Body.Close()` to prevent resource leaks
- Check `io.ReadAll` on unbounded input → add `io.LimitReader`
