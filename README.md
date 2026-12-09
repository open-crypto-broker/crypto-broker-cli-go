# Crypto Broker CLI

## Usage

The Crypto Broker CLI is a CLI-type example program written in Golang that allow users to interact with a Crypto Broker Server using crypto-broker-client-go library.

Private keys passed to `sign-data --key` or `sign-certificate --caKey` must be
PKCS#8 DER or a single headerless PEM block labeled `PRIVATE KEY`. Verification
keys passed to `verify-data --key` must be SubjectPublicKeyInfo DER or a single
headerless PEM block labeled `PUBLIC KEY`. PEM files may contain only that one
block and surrounding whitespace. The client decodes PEM to DER and forwards DER
unchanged for server validation. PKCS#1 and SEC1 private keys, PKCS#1 public keys,
and certificates used as verification keys are not supported. ML-DSA uses the
same private-key PEM label and seed-only RFC 9881 private keys; expanded/combined
keys and custom ML-DSA labels are not supported. CA certificates, CSRs, and
signature output formats are unchanged.

## Development

This section covers how to contribute to the project and develop it further.

### Pre-requisites

A version of [Golang](https://go.dev/doc/install) > 1.25 installed on your local machine is required in order to run it locally from terminal. For building the Docker image, you need to have Docker/Docker Desktop.

For running the commands using the `Taskfile` tool, you need to have Taskfile installed. Please check the documentation on [how to install Taskfile](https://taskfile.dev/installation/). If you don't have Taskfile support, you can directly use the commands specified in the Taskfile on your local terminal, provided you meet the requirements.

Please note, that `Taskfile` may use `.env` file as source of environment variables. For convenience, please copy `.env.example` file into `.env` and adjust env variables.

To contribute to this project please configure the custom githooks for this project:

```bash
git config core.hooksPath .githooks
```

This commit hook will make sure the code follows the standard formatting and keep everything consistent.

### Building

#### Compiling the Go binaries

For testing the application, you can build the local CLI with the following command:

```shell
task build
```

This will also save a checksum of all the file `sources` in the Taskfile cache `.task`.
This means that, if no new changes are done, re-running the task will not build the app again.

#### Building the Docker image

For building the image for local use, you can use the command:

```shell
task build-docker [TAG=opt]
```

The TAG argument is optional and will apply a custom image tag to the built images. If not specified, it defaults to `latest`. This will create a local image tagged as `server_app:TAG`, which will be saved in your local Docker repository. If you want to modify or append args to the build command, please refer to the one from the Taskfile.

##### Container runtime user

The image runs as a **non-root** user (uid/gid `1000` by default) and connects to the Crypto Broker server over a shared Unix socket in `/tmp/open-crypto-broker`. The server creates that socket with mode `0600` (owner-only), so **the client must run as the same uid as the server**. Both images default to `1000`, so the out-of-the-box setup works.

If you build the server for a different uid, rebuild this client with the matching `APP_UID` / `APP_GID` build args so it can still connect:

```shell
docker build -f docker/Dockerfile --build-arg APP_UID=1500 --build-arg APP_GID=1500 -t go-client-cli .
```

Both containers must also share the same `/tmp` volume (a fresh named volume is recommended) so the client can see the server's socket.

### Testing

To invoke local CI pipeline run

```shell
task ci
```

You can do a local end2end testing of the application yourself with the provided CLI. To run the CLI, you first need to have the [Crypto Broker server](https://github.com/open-crypto-broker/crypto-broker-server/) running in your Unix localhost environment. Once done, you can run one of the following in another terminal:

```shell
task test-hash-data
# or
task test-sign-certificate
```

For the sign command you need to have the [deployment repository](https://github.com/open-crypto-broker/crypto-broker-deployment) in the same parent directory as this repository. Check the command definitions in the `Taskfile` file to run your own custom commands.

For OpenBao tests, first run `task openbao:setup` in the deployment repo.
Start the server with `CRYPTO_BROKER_PROFILES_DIR` pointing to its
`example-profiles/kms` directory and `CRYPTO_BROKER_KMS_DIR` pointing to `configs`.
The profile name remains `Default`; KMS is enabled by that profile file's global settings.

```shell
task kms:test-encrypt-data
task kms:test-decrypt-data
task kms:test-sign-certificate
```

Encryption/decryption use `secret_1`; certificate signing uses `signing_key`.
Override either task's key ID with `KMS_KEY_ID=your-key-id`. The KMS signing task
uses the same CSR as `test-sign-certificate`, but sends only the
key ID instead of a private key or CA certificate. The server retrieves both
from OpenBao. Both signing tasks save the result to `tmp-tests/cert-response.pem`
(or `TEST_OUTPUT_DIR` when configured).

More thorough testing is also provided in the deployment repository. The same pipeline will run in GitHub Actions when submitting a Pull Request, so it is recommended to also clone and run the testing of the deployment repository.

## Support, Feedback, Contributing

Contribution and feedback are encouraged and always welcome. For more information about how to contribute, the project structure, as well as additional contribution information, see our [Contribution Guidelines](CONTRIBUTING.md).

## Security / Disclosure

If you find any bug that may be a security problem, please follow our instructions at [in our security policy](./SECURITY.md) on how to report it. Please do not create GitHub issues for security-related doubts or problems.

## Code of Conduct

We as members, contributors, and leaders pledge to make participation in our community a harassment-free experience for everyone. By participating in this project, you agree to abide by its [Code of Conduct](https://github.com/open-crypto-broker/.github/blob/main/CODE_OF_CONDUCT.md) at all times.

## Licensing

Copyright 2025 SAP SE or an SAP affiliate company and Open Crypto Broker contributors. Please see our [LICENSE](LICENSE) for copyright and license information.
