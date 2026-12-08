# Go Authentication

A Go authentication API built with Fiber and PostgreSQL. Users register with an email address, verify it through an emailed link, and sign in to receive a JWT valid for 24 hours. The service stores bcrypt password hashes and supports password changes and recovery.

## Run locally

1. Install Go 1.26.4 or later. Create a PostgreSQL database and give the application user permission to create and update tables. GORM migrates the user table on startup.
2. From the repository root, copy the environment template into the Go module directory.

   ```sh
   cd go-auth
   cp example_env .env
   ```

3. Edit `.env` with your local settings.

   - Set `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, and `DB_NAME` for your PostgreSQL database.
   - Set `JWT_SECRET` to a private, randomly generated signing key.
   - Set `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, and `SMTP_PASS` for verification and password-reset emails. The service uses `SMTP_USER` as the sender address.
   - Set `APP_BASE_URL=http://localhost:3008/auth` for local email links. The server listens on port `3008`, which is fixed in `main.go`.

4. Start the server from `go-auth/`.

   ```sh
   go run .
   ```

5. In a second terminal, check that the API is responding.

   ```sh
   base_url=http://localhost:3008/auth
   curl "$base_url/health"
   ```

   The response contains `"status":"ok"` and `"service":"go-auth"`.

## Register, verify, and sign in

Use the same terminal where you set `base_url`. Replace `ada@example.com` in both requests with an address where you can receive the verification email.

```sh
curl -X POST "$base_url/register" \
  -H 'Content-Type: application/json' \
  -d '{"name":"Ada","email":"ada@example.com","password":"example-passphrase"}'
```

Registration returns HTTP `201`. You can include an optional `phone` field. Open the verification link in your inbox to call `GET /auth/verify-email?token=...`. Once the API confirms verification, sign in with the same credentials.

```sh
curl -X POST "$base_url/login" \
  -H 'Content-Type: application/json' \
  -d '{"email":"ada@example.com","password":"example-passphrase"}'
```

Copy the `token` value from the login response into the following command to access the protected route.

```sh
token='paste-login-token-here'
curl "$base_url/profile" -H "Authorization: Bearer $token"
```

The profile response is `{"message":"Authenticated user"}`. To sign out, call `POST /auth/logout` and discard the JWT on the client. Issued tokens remain valid until they expire.

## Change or recover a password

Send the following requests with `Content-Type: application/json`. Both password flows require matching `new_password` and `confirm_new_password` values.

- **Change a known password.** Send `email`, `current_password`, `new_password`, and `confirm_new_password` to `POST /auth/change-password`.
- **Request a reset.** Send `email` to `POST /auth/forgot-password`. The response is the same whether or not the address is registered.
- **Complete a reset.** Copy the `token` query parameter from the emailed reset link. Submit it in the JSON body of `POST /auth/reset-password` with `new_password` and `confirm_new_password`.
