## Wallet Transfer Service

Go service for wallet-to-wallet transfers with:
- idempotent `POST /transfers`
- double-entry ledger writes
- transfer states: `PENDING`, `PROCESSED`, `FAILED`
- transactional safety for concurrent updates

### Run with Docker

```bash
docker compose up --build -d
```

App runs on `http://localhost:8080`.

### Quick API check

```bash
curl http://localhost:8080/health
```

Create wallets:

```bash
curl -X POST http://localhost:8080/wallet \
  -H "Content-Type: application/json" \
  -d '{"owner":"alice","balance":1000}'
```

Get wallet balance:

```bash
curl http://localhost:8080/wallet/<WALLET_UUID>
```

Transfer:

```bash
curl -X POST http://localhost:8080/transfers \
  -H "Content-Type: application/json" \
  -d '{"idempotency_key":"k1","from_wallet_id":"<FROM_UUID>","to_wallet_id":"<TO_UUID>","amount":300}'
```
