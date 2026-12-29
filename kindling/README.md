# Tonary’s Kindling roles

This directory holds Tonary’s instruction supplements for [Kindling](https://github.com/katl-dev/orchestrator). The operator selects the installed revision. Kindling reads the installed files at startup and on reload. Editing a worktree or merging a pull request leaves the running instructions unchanged.

The binary supplies shared instructions, role templates and result schemas. Setting a role’s `instructions` replaces its built-in supplement. Compare each override with the corresponding upstream role when upgrading Kindling, especially the result fields and the actions a role can request.

## Which instructions apply

| Supplement | Responsibility |
| --- | --- |
| [Planner](roles/planner.md) | Trace an operation to its owner and plan a change that can be verified independently. |
| [Implementer](roles/implementer.md) | Apply the plan through the owning operation and exercise plausible failures. |
| [Designer](roles/designer.md) | Resolve design questions and account for the work that follows. |
| [Triager](roles/triager.md) | Identify what would unblock an attempt. |
| [Risk judge](roles/risk-judge.md) | Select the review appropriate to the consequences of a mistake. |
| [Resolver](roles/resolver.md) | Reconcile a change with the updated base. |
| [Rechecker](roles/rechecker.md) | Assess whether a rebase affects a review. |
| [Diagnoser](roles/diagnoser.md) | Investigate a stopped attempt. This supplement is optional and disabled in the initial setup. |

The [application structure](../docs/design/architecture.md#application-structure) gives examples for the roles to work from. Review the consequence of a misplaced decision. A different directory name alone is no defect.

## Install a reviewed revision

Keep the instance configuration, credentials, model choices and state outside this repository. In the operator’s configuration, each enabled role points to a file relative to that configuration. For example, the planner’s `instructions` setting is `"roles/planner.md"` under `[roles.planner]`. Other roles can retain the built-in supplement.

1. Fetch the default branch with `jj git fetch --remote origin --branch main` and inspect the revision you intend to install. Check the role changes against the installed Kindling version.
2. Export the reviewed files into a fresh staging directory. The following Bash example uses the fetched main commit. Confirm the printed commit matches the revision you reviewed before continuing.

   ```bash
   revision=$(jj --ignore-working-copy log --no-graph -r main@origin -T commit_id)
   printf '%s\n' "$revision"
   ```

   ```bash
   (
     set -eu
     stage=$(mktemp -d)
     printf 'Staged roles in %s\n' "$stage"
     for role in planner implementer designer triager risk-judge resolver rechecker diagnoser; do
       jj --ignore-working-copy file show -r "$revision" "kindling/roles/$role.md" > "$stage/$role.md"
       test -s "$stage/$role.md"
     done
   )
   ```

3. Install the complete staged set as the configuration’s `roles/` directory. Keep the previous set available until validation succeeds. Avoid a link into a mutable checkout.
4. Run `kindling mounts -config "$config"` with the instance configuration path in `config`. This loads the configured supplements without starting work. If validation fails, restore the previous set. For a running instance, reload through its usual launcher after validation. A stopped instance will read the files on its next start.

## Provenance

The supplements adapt [Kindling’s role instructions](https://github.com/katl-dev/orchestrator/tree/main/kindling/roles) for Tonary. The [upstream MIT licence](roles/LICENSE) accompanies them.
