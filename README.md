# t05-nyc-lien-radar (Go module)

Air-gapped NYC tax-lien commercial parcel screening wrapper over 264,142 public records.

- Module path: `github.com/kolwqaj9-cpu/t05-nyc-lien-radar`
- Certificate gate: https://determinationdata.com/statutory-desk/?sku=t05-nyc-lien-radar&gate=certificate&src=pkg_go_dev
- Facts: 264,142 NYC tax-lien commercial parcel rows, air-gapped offline screening, Ed25519 certificate

```go
import lienradar "github.com/kolwqaj9-cpu/t05-nyc-lien-radar"
url := lienradar.GateURL("pkg_go_dev")
```

Thin wrapper only: no bundled dataset, no paid data shipped; the gate above issues the certificate tier.
