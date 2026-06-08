# TLS Credential Bootstrap

Job Assassin serves exclusively over HTTPS. On first run, if no TLS credentials exist, it automatically generates a self-signed certificate authority (CA) and a server certificate.

## Generated Files

All TLS files are written to `$XDG_CONFIG_HOME/job-assassin/tls/` (default: `~/.config/job-assassin/tls/`):

| File | Description |
|------|-------------|
| `root.pem` | Root CA private key |
| `root.crt` | Root CA certificate (10-year validity) |
| `server.pem` | Server private key |
| `server.crt` | Server certificate (45-day validity) |
| `server.bundle.crt` | Server cert + root CA concatenated (used by the server) |

## Certificate Details

- **Algorithm:** RSA 2048-bit
- **Root CA validity:** 10 years
- **Server cert validity:** 45 days
- **SANs covered:** `127.0.0.1`, `::1`, `localhost`, `*.localhost`

## Trusting the CA in Your Browser

Because the certificate is self-signed, browsers will show a security warning by default. To suppress this warning, import `root.crt` into your operating system or browser's trust store as a trusted CA.

**macOS (Keychain):**

```sh
sudo security add-trusted-cert -d -r trustRoot \
  -k /Library/Keychains/System.keychain \
  ~/.config/job-assassin/tls/root.crt
```

**Linux (system store):**

```sh
sudo cp ~/.config/job-assassin/tls/root.crt /usr/local/share/ca-certificates/job-assassin.crt
sudo update-ca-certificates
```

## Regenerating Certificates

Delete the `tls/` directory and restart Job Assassin. New credentials will be generated automatically.

```sh
rm -rf ~/.config/job-assassin/tls/
job-assassin
```

> **Note:** The generated credentials are intended for local development use only. They are NOT suitable for production or internet-facing deployments.
