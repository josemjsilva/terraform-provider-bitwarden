# Releasing

Releases are cut by pushing a version tag on `main`. The [release workflow](.github/workflows/release.yml) then:

1. checks that the tag is semver (`v1.2.3`) and that it points at a commit on `main`;
2. runs the tests;
3. builds the provider for every platform with GoReleaser;
4. signs the checksums with the project's GPG key;
5. publishes a GitHub release.

The Terraform Registry picks up new GitHub releases automatically.

## Cutting a release

```sh
git checkout main && git pull
git tag v0.2.0
git push origin v0.2.0
```

Then follow the run in the repository's **Actions** tab. When it finishes, the release appears under **Releases**, and on the [Terraform Registry](https://registry.terraform.io/providers/josemjsilva/bitwarden) a few minutes later.

### Picking the version

Follow [semantic versioning](https://semver.org/):

| Change | Bump | Example |
|---|---|---|
| Bug fix, no config changes needed | patch | `v0.2.0` → `v0.2.1` |
| New resource, attribute or item type | minor | `v0.2.1` → `v0.3.0` |
| Users must change their config or state | major | `v0.3.0` → `v1.0.0` |

While the version is `0.x`, breaking changes go in a minor bump.

Pre-releases such as `v0.3.0-rc.1` work too.

### If a release fails

- **The tag is wrong or the build broke:** delete the tag (`git push --delete origin v0.2.0 && git tag -d v0.2.0`), fix the problem on `main`, then tag again.
- **The release has already been published:** never move or reuse a published tag. Terraform users pin versions, and the registry caches them. Release a new patch version instead.

## One-time setup

These steps are already done for this repository and are listed for reference.

### Signing key

The registry only accepts releases signed with a GPG key that you've registered with it. The key used for signing is stored in two GitHub Actions secrets:

| Secret | Content |
|---|---|
| `GPG_PRIVATE_KEY` | ASCII-armored private key (`gpg --armor --export-secret-keys <fingerprint>`) |
| `PASSPHRASE` | Passphrase of that key |

To rotate the key, generate a new one with `gpg --full-generate-key` (RSA 4096), update both secrets, and add the new public key to the registry. Leave the old public key registered, or releases signed with it will stop verifying.

### Terraform Registry

1. Sign in to [registry.terraform.io](https://registry.terraform.io) with the GitHub account that owns the repository.
2. Under **User Settings → Signing Keys**, add the public key (`gpg --armor --export <fingerprint>`).
3. Go to **Publish → Provider**, then choose this repository.

The registry imports every existing release and installs a webhook, so later tags publish without any manual step.
