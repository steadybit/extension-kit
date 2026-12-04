# Wording

Everything an extension reports is shown to users: in the Steadybit platform, in its experiment editor and run views,
in the [Reliability Hub](https://hub.steadybit.com), to AI assistants through MCP, and in the CLI. These rules keep that
text consistent across all extensions, whichever kit it comes from.

- [Capitalization](#capitalization)
- [Punctuation](#punctuation)
- [Which texts this applies to](#which-texts-this-applies-to)
- [Reliability Hub](#reliability-hub)

## Capitalization

Use **sentence case**, like the Steadybit platform: capitalize the first word and proper nouns, write everything else
in lowercase. This follows the
[Google developer documentation style guide](https://developers.google.com/style/capitalization).

| Do                                  | Don't                                |
|-------------------------------------|--------------------------------------|
| `Fill memory of a Linux host`       | `Fill Memory of a Linux Host`        |
| `Include hostnames`                 | `Include Hostnames`                  |
| `Traffic filter`                    | `Traffic Filter`                     |
| `Example target` / `Example targets` | `Example Target` / `Example Targets` |

- **Product and vendor names keep the vendor's spelling**: `AWS`, `Azure`, `New Relic`, `ElastiCache`,
  `Azure Service Bus`, `gRPC`, `k6`, `PromQL`, `.NET`, `NGINX`. Generic words around them are lowercase:
  `Datadog monitor`, `Grafana alert rule`, `AWS account`, `New Relic account ID`.
- **Acronyms stay in capitals**: `HTTP`, `CPU`, `DNS`, `TLS`, `ID`.
- **Kubernetes API kinds keep their spelling** (UpperCamelCase, never split into words), as in the
  [Kubernetes style guide](https://kubernetes.io/docs/contribute/style/style-guide/#use-upper-camel-case-for-api-objects):
  `Pod`, `Node`, `Namespace`, `Deployment`, `DaemonSet`, `StatefulSet`, `ReplicaSet`, `Service`, `Ingress`, `Job`,
  `CronJob`, `ConfigMap`, `Secret`, `HorizontalPodAutoscaler`. Words that aren't API kinds are lowercase: `cluster`,
  `container`, `workload`, `node pool`, `probe`. So: `Kubernetes cluster`, `Kubernetes Deployment`,
  `Expected Pod startup time`.
- **Headings inside Markdown texts** (advice texts, widget Markdown) are sentence case too: `## How to fix it`.

## Punctuation

- **Labels, names and titles don't end with a full stop**: `Latency`, `Response status`, `Block traffic`.
- **Descriptions end with a full stop**, or with a question mark when they ask the user something. Short phrases are
  fine: `Latency to add before forwarding to the dependency.`, `How long should the fault be injected?`
- **Error titles are titles**: short, no full stop: `Failed to start action`, `Process is required`. Put the
  explanation into the error's detail.
- **Error details written for users end with a full stop**: `Set either a PID or a process name.` A detail that passes
  on the text of a Go error, as `extension_kit.ToError` does, stays as it is.
- **Go error strings keep Go's convention**: lowercase, no full stop (`failed to list processes`), because they are
  joined into longer messages such as `title: detail`.

## Which texts this applies to

These rules apply to every text that users read: labels, descriptions, categories, hints, widget titles, error
messages, the labels of target selection templates (shown as "Prefill query with" links) and so on. Identifiers
aren't text for users and keep their own rules: IDs, parameter and attribute names (`k8s.cluster-name`), enum values
and option values.

## Reliability Hub

The [Reliability Hub](https://hub.steadybit.com) describes every extension, action, target type and advice again, in
[reliability-hub-db](https://github.com/steadybit/reliability-hub-db). Labels there must match the labels in the
extension's code, so change both together. See its
[content conventions](https://github.com/steadybit/reliability-hub-db/blob/main/CONVENTIONS.md).
