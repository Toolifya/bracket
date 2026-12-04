# Security Policy

## Supported versions

Security fixes are applied to the latest minor release on the default branch.
Older minor releases may receive fixes when the issue is trivial to backport,
but no long-term support is promised.

| Version | Supported |
| --- | --- |
| `1.0.x` | ✅ |
| Older `1.x` | Best effort |

## Reporting a vulnerability

Please do **not** open a public GitHub issue for security problems.

Report privately to **yigitdevran67@gmail.com** with:

- A short description and impact.
- Steps to reproduce or a minimal proof of concept.
- Affected version or commit.
- Any suggested fix or mitigation.

You can also use GitHub's private security advisory flow if it is enabled for
`Toolifya/bracket`.

## Our process

- We aim to acknowledge a report within **72 hours**.
- We will confirm the issue, prepare a fix and coordinate disclosure.
- Critical issues target a release within **7 days**; timing depends on
  complexity and downstream coordination.
- Please give us reasonable time to release a fix before public disclosure.

## Scope

In scope:

- The framework packages in this repository.
- Generated code produced by `bracket generate`.
- The `bracket` CLI.
- Documentation examples that could encourage an insecure deployment.

Out of scope:

- Vulnerabilities in application code built with Bracket.
- Misconfiguration of reverse proxies, TLS or hosting providers.
- Denial-of-service reports that require unrealistic resources without a
  practical mitigation.
- Dependency issues in third-party code; Bracket has no runtime dependencies.

## Güvenlik açığı bildirimi

Güvenlik açıklarını genel GitHub issue'su olarak açmayın. Lütfen yukarıdaki
e-posta adresine özel olarak bildirin. Raporunuzda etkilenen sürümü, tekrar
üretme adımlarını ve olası etkiyi belirtin. Bildirimi aldıktan sonra 72 saat
içinde dönüş yapmayı, düzeltmeyi koordine etmeyi ve kritik sorunlar için
mümkün olan en kısa sürede yeni sürüm yayınlamayı hedefliyoruz.
