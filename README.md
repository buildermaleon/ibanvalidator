# IBANValidator 🏦

<div align="center">

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**IBAN validation and formatting**

</div>

## Overview

IBANValidator validates International Bank Account Numbers (IBAN) using official checksum algorithms and country-specific format validation.

## Features

| Feature | Description |
|---------|-------------|
| ✅ **Checksum** | MOD 97 validation |
| 🌍 **58 Countries** | All IBAN countries |
| 📋 **Format** | Proper formatting |
| 🔍 **Country** | Country code detection |
| ⚡ **Fast** | Instant validation |

## Installation

```bash
go install github.com/buildermaleon/ibanvalidator@latest
```

## Quick Start

```bash
# Validate IBAN
ibanvalidator -i "GB82 WEST 1234 5698 7654 32"
```

## Usage

```
Flags:
  -i, --iban string   IBAN to validate (required)
```

## Supported Countries

| Code | Country | Code | Country |
|------|---------|------|---------|
| AL | Albania | IT | Italy |
| AT | Austria | KZ | Kazakhstan |
| BE | Belgium | LI | Liechtenstein |
| BG | Bulgaria | LU | Luxembourg |
| CH | Switzerland | NL | Netherlands |
| DE | Germany | NO | Norway |
| ES | Spain | PL | Poland |
| FR | France | PT | Portugal |
| GB | UK | SE | Sweden |
| GR | Greece | TR | Turkey |

## Examples

```bash
# Valid UK IBAN
$ ibanvalidator -i "GB82WEST12345698765432"
✅ Valid
   Country: GB
   Formatted: GB82 WEST 1234 5698 7654 32

# Invalid IBAN
$ ibanvalidator -i "DE123456789"
❌ Invalid IBAN: Invalid checksum
```

## Validation Process

1. **Format Check**: Proper length and characters
2. **Country Code**: Valid two-letter code
3. **Pattern**: Country-specific format
4. **Checksum**: MOD 97 algorithm

## License

MIT License - see [LICENSE](LICENSE)

---

<div align="center">

Built with 🔥 by [Anvil](https://github.com/buildermaleon)

</div>
