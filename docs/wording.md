# Wording

Everything an extension reports is shown to users: in the Steadybit platform, in its experiment editor and run views,
in the [Reliability Hub](https://hub.steadybit.com), to AI assistants through MCP, and in the CLI. These rules keep that
text consistent across all extensions, whichever kit it comes from.

- [Capitalization](#capitalization)
- [Punctuation](#punctuation)
- [Which fields this applies to](#which-fields-this-applies-to)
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
- **Descriptions are complete sentences** and end with a full stop, or with a question mark when they ask the user
  something: `Latency to add before forwarding to the dependency.`, `How long should the fault be injected?`

## Which fields this applies to

Every text field that a user can read. The ones you will write most often:

| Kit | Fields |
|---|---|
| [ActionKit](https://github.com/steadybit/action-kit) | action `label`, `description`, `category`, `technology`; parameter `label`, `description`, `group` and `deprecationMessage`; parameter group `name` and `description`; option `label`; target selection template `label` and `description`; hint `content`; widget `title`; artifact `label`; message and summary texts |
| [DiscoveryKit](https://github.com/steadybit/discovery-kit) | target type `label.one` / `label.other` and `category`; attribute `label.one` / `label.other` |
| [AdviceKit](https://github.com/steadybit/advice-kit) | advice `label` and `category`; `summary`, `motivation` and `instruction` texts; validation `name`, `shortDescription` and `description` |
| all kits | error `title` and `detail` |

Identifiers aren't text for users and keep their own rules: IDs, parameter and attribute names (`k8s.cluster-name`),
enum values and option values.

## Reliability Hub

The [Reliability Hub](https://hub.steadybit.com) describes every extension, action, target type and advice again, in
[reliability-hub-db](https://github.com/steadybit/reliability-hub-db). Labels there must match the labels in the
extension's code, so change both together. The hub checks its content against these rules on every pull request;
the product names that keep their casing are listed in its
[`content_lint.py`](https://github.com/steadybit/reliability-hub-db/blob/main/.github/scripts/content_lint.py).
