# sutura-demo-gateway-go

**Intentionally vulnerable demo application. Do not deploy. Contains no real secrets.**

A small Go API gateway used to demonstrate TCS Sutura, an AI-assisted vulnerability
remediation console. GitHub code scanning (CodeQL) and Dependabot report the weaknesses
below; fixes arrive as pull requests for human review.

Deliberate weaknesses: string-built SQL, shell commands from input, unchecked file paths,
open redirect, server-side requests to caller-supplied URLs with certificate checks off,
reflected HTML, DES and MD5, and outdated modules (gin, jwt-go, golang.org/x/net,
golang.org/x/crypto, yaml.v2). There is no exploit code. All data is fictional.

The pinned modules and `go.sum` are deliberate; CI builds and tests on every push.
