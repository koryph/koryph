<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Credentials

Work that needs a credential is an **action**: a command the project defines and an approver signs. `koryph use NAME`
runs it. The vault's own tool gives the value straight to the command. Output is hidden unless the user lists the action
in `show`; then check what the command prints, as masking misses a value that is encoded or changed. The settings are
in [config](https://koryph.build/user/config/).

## Rules for agents

- Run an action by its name. Never run a vault's tool, print a credential or ask for one to be pasted.
- For another command or variant, write a plan that adds an action.
- Hidden output leaves only the exit status. If that is not enough, ask the owner; never change an action to show more.

## Writing an action

- `files` names every project file the command runs, helpers too. koryph does not find a missing one.
- The script reads a credential from its environment. It passes it on by standard input, the environment or a file in
  `$KORYPH_RUN_DIR`, never as an argument, and never prints it: no `set -x`.
- It takes the credential out of its environment first, as the examples do, so that only the tool that needs it gets it.
- `$KORYPH_RUN_DIR` is removed after the run. Point a tool that saves its login there, and store no copy anywhere else:
  not in a configuration file, a log or a transcript.
- The target is fixed in the script. Staging and production are two actions.

## Connecting a vault

| Vault               | In `credentials.toml`                                                                                                      | A reference               |
| ------------------- | -------------------------------------------------------------------------------------------------------------------------- | ------------------------- |
| Proton Pass         | `run = ["/path/pass-cli", "run", "--"]`                                                                                    | `pass://vault/item/field` |
| 1Password           | `run = ["/path/op", "run", "--"]`                                                                                          | `op://vault/item/field`   |
| AWS Secrets Manager | `read = ["/path/aws", "secretsmanager", "get-secret-value", "--query", "SecretString", "--output", "text", "--secret-id"]` | the secret's name or ARN  |
| OpenBao             | `read = ["/path/bao", "kv", "get", "-mount=secret", "-field=value"]`, `keep = ["BAO_ADDR"]`                                | the secret's path         |

Agents run as you, so the vault sets the limit: sign its tool in with read access to one vault that holds only these
credentials, and an end date. Deny the tool to agents in their harness's settings too.

### Limited access

**Proton Pass:** a personal access token with the `viewer` role reads one vault until its end date. The user makes it:

```text
pass-cli pat create --name agents --expiration 3m
pass-cli pat access grant --personal-access-token-name agents --vault-name <vault> --role viewer
```

The token is shown once. Keep it in the system's keychain, never in a file of the project. A sign-in with it lasts two
hours. To renew it unattended, let `run` name a script of your own, outside the project, that signs in again when needed,
with a `PROTON_PASS_SESSION_DIR` of its own so that your own sign-in stays apart, and then runs
`pass-cli run -- "$@"`. koryph's own project has not tried such a script yet.

**1Password:** a service account with `read_items` on one vault and an expiry does the same.

## Examples

Each script is an action's `command`, and its tools come from the project's dev shell.

**Create a host.** OpenTofu's provider reads its token from the environment. A non-sensitive output of the
configuration names the host; to see it, list the action in `show`, which needs a vault with `run`.

```sh
#!/bin/sh
set -eu
exec tofu -chdir=infra apply -input=false -auto-approve
```

**Push an image.** The login stays in the run's directory.

```sh
#!/bin/sh
set -eu
token=$REGISTRY_TOKEN
unset REGISTRY_TOKEN
auth=$KORYPH_RUN_DIR/auth.json
image=$(nix build --no-link --print-out-paths .#image)
printf %s "$token" |
  skopeo login --authfile "$auth" --username ci --password-stdin registry.example.com
# The image is this build's own, so no signature policy applies to it.
skopeo --insecure-policy copy --authfile "$auth" "docker-archive:$image" docker://registry.example.com/app:latest
```

**Deploy.** The copy is the pushed main branch, and the destination is fixed.

```sh
#!/bin/sh
set -eu
token=$DEPLOY_TOKEN
unset DEPLOY_TOKEN
revision=$(git rev-parse HEAD)
curl --fail --silent --show-error --config - https://deploy.example.com/hooks/app <<EOT
header = "Authorization: Bearer $token"
data = "revision=$revision"
EOT
```

**Use a database on a host.** The client runs here, and `ssh` carries it through a socket in the run's directory. koryph
ends the tunnel with the action, but not one started with `ssh -f`.

```sh
#!/bin/sh
set -eu
password=$DB_PASSWORD
unset DB_PASSWORD
socket=$KORYPH_RUN_DIR/.s.PGSQL.5432
ssh -N -o ExitOnForwardFailure=yes -L "$socket:127.0.0.1:5432" db-host &
until [ -e "$socket" ]; do
  kill -0 $!
  sleep 1
done
PGPASSWORD=$password psql -h "$KORYPH_RUN_DIR" -U app -v ON_ERROR_STOP=1 -f migrations/next.sql app
```

## Keys for ssh

A vault's own SSH agent can hold the keys of the compute hosts; koryph takes no part. Name its socket for those hosts
only:

```text
Host build1
  IdentityAgent ~/.ssh/proton-pass-agent.sock
  IdentityFile ~/.ssh/build1.pub
  IdentitiesOnly yes
```
