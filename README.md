# 🏦 Collateralized Loan Verification with Attested BTC Price  

**Verifiable Crypto-Collateralized Loan Approval with Blocky Attestation**  

## 📖 Overview  

This is a demo of a **tamper-proof loan verifier** built with **Go** and **WebAssembly (WASM)**, using the **Blocky Attestation Service (AS)**.  

It checks whether a given amount of **Bitcoin (BTC) collateral** is enough to cover a requested **USD loan** by pulling real-time BTC prices from **CoinMarketCap's API**.  

All computations run inside a **Trusted Execution Environment (TEE)** with **cryptographic attestation**.  

---

## ✨ Features  

- **Attested Computations** – calculations run inside a TEE with verifiable proofs  
- **Secure Secrets** – API keys are encrypted, used once, and wiped  
- **Structured Errors** – clean JSON outputs for success and failure  
- **CLI Friendly** – one-command builds and runs with `make`  

---

## ⚙️ Prerequisites  

- Go 1.23 (supported: 1.19–1.23)  
- Docker  
- Blocky Tools:  

```bash
curl -s https://raw.githubusercontent.com/blocky/compiler/main/install.sh | bash
curl -s https://raw.githubusercontent.com/blocky/attestation-service-cli/main/install.sh | bash
```

- JSON processor (`jq`):  

```bash
# macOS
brew install jq  

# Linux
apt install jq  
```

---

## 🚀 How It Works  

1. **Build**: Compile Go → WASM using `bky-c build`  
2. **Attest**: Run the WASM in a TEE with Blocky AS  
3. **Logic**:  
   - Parse input (collateral, loan)  
   - Fetch BTC price via CoinMarketCap API  
   - Compute if `collateral * price >= loan`  
   - Return JSON result  

---

## 🔑 Inputs & Secrets  

- **Inputs**: Public params like `collateral (BTC)` and `loan (USD)` → included in proofs  
- **Secrets**: Private values (e.g., API keys) → encrypted, never exposed  

---

## 🔐 API Keys  

- **CoinMarketCap API Key**  
- **Blocky Portal API Key**  

---

## 🛠️ Makefile Targets  

- `make build` → Compile to WASM (`tmp/x.wasm`)  
- `make run` → Run loan check with valid input  
- `make run-error` → Run with invalid input  
- `make clean` → Remove build artifacts  
- `make check` → Verify tools are installed  

---

## 📥 Configure Inputs  

- Edit `fn-call.json` → success case  
- Edit `fn-call-error.json` → failure case  

---

## ▶️ Invoke Function  

```bash
make run        # Builds + runs success case
make run-error  # Runs failure case
```

---

## 📊 Sample Outputs  

✅ **Success Case**  

```json
{
  "success": true,
  "error": "",
  "value": {
    "collateral_ok": true,
    "current_price": 62345.67
  }
}
```

❌ **Failure Case**  

```json
{
  "success": false,
  "error": "invalid collateral: strconv.ParseFloat: parsing \"abc\": invalid syntax",
  "value": null
}
```

---
