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

---

# t05-nyc-lien-radar — Public Fingerprint Layer (public verification layer)

**Publisher:** Strata Data LLC (dba Determination Data) · Business entities / commercial parcels only · Non-FCRA
**Scope disclosure:** NYC DOF tax-lien catalog, commercial parcels only (tax_class_code = 4); residential classes 1 and 2 excluded.


This public layer exposes **all 62100 matched commercial tax-lien parcel records** from the `t05-nyc-lien-radar` SKU payload object in R2.

| Field | Public value |
|---|---|
| `record_fingerprint` | SHA-256 derived 16-hex parcel key (formula below) |
| `masked_key_prefix` | First 8 hex chars for lookup sharding |
| `jurisdiction` | `US-NY` |
| `cycle` | `[LOCKED_TIER_149]` |
| `tax_class_code` | `[LOCKED_TIER_149]` |
| `building_class` | `[LOCKED_TIER_149]` |
| `zip_code` | `[LOCKED_TIER_149]` |
| `water_debt_only` | `[LOCKED_TIER_149]` |
| `unlock_checkout_url` | Per-SKU checkout deep link (src tag identifies this repo) |

## How to reproduce a fingerprint locally
`record_fingerprint = SHA-256('STRATA_BAIT_PUBLIC_V2::PARCEL:' + BOROUGH + '-' + BLOCK + '-' + LOT)[:16]` where BOROUGH / BLOCK / LOT are the NYC DOF catalog codes (borough as published: 1..5).

## Locked payload columns
Locked columns of the catalog row (all present in the SKU payload): `cycle`, `tax_class_code`, `building_class`, `zip_code`, `water_debt_only` = `[LOCKED_TIER_149]`.

## Unlock the Full Orthogonal Workpaper ($149 One-Time Software Tool License)
https://determinationdata.com/checkout/mor?sku=t05-nyc-lien-radar&gate=certificate&src=bait_github_t05-nyc-lien-radar

Pure static · 100% local execution · no third-party trackers (the only outbound link is the checkout URL above) · SHA-256 lineage recorded in the SKU's R2 delivery manifest. Under the $200/$250 corporate-card small-software expense threshold; no vendor onboarding approval required.
