# Wording

Everything an extension reports is shown to users: in the Steadybit platform, in its experiment editor and run views,
in the [Reliability Hub](https://hub.steadybit.com), to AI assistants through MCP, and in the CLI. These rules keep that
text consistent across all extensions, whichever kit it comes from.

- [Capitalization](#capitalization)
- [Punctuation](#punctuation)
- [Tone](#tone)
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
- **Resources inside a product are ordinary words**, even when the product names them as a type: `Kubernetes pod`,
  `Drain a Kubernetes node.`, `Find pods by cluster, namespace and deployment`, `ECS task`, `Lambda function`,
  `S3 bucket`. Only the product or service name keeps the vendor's spelling, also when it sounds like its resource:
  `Azure Virtual Machines` (the service), but `virtual machine` (the resource).
- **Words with a capital inside keep their spelling** everywhere, never lowercased or split into words: `DaemonSet`,
  `StatefulSet`, `ReplicaSet`, `CronJob`, `ConfigMap`, `HorizontalPodAutoscaler`, `PodAntiAffinity`, `DynamoDB`,
  `vSphere`. So: `Kubernetes DaemonSet`, `Rollout restart DaemonSet`.
- **Headings inside Markdown texts** (advice texts, widget Markdown) are sentence case too: `## How to fix it`.
- **Running text follows the same capitalization rules** as labels: descriptions, advice texts, Hub summaries and
  captions. Words that often slip are generic ones: `chaos engineering`, `network interface`, `extension`, `agent`,
  `experiment`, `experiment editor`.
- **Name another action, target type or parameter by its label**, spelled exactly as the label and in double quotes:
  `Use the "Check partitions" action instead.`, `Set "Include hostnames" to narrow the attack.` A link to the entry
  needs no quotes: its link text is the label. When a label changes, search for it in descriptions and summaries, and
  change those texts too.

## Punctuation

- **Labels, names and titles don't end with a full stop**: `Latency`, `Response status`, `Block traffic`.
- **Descriptions end with a full stop**, or with a question mark when they ask the user something. Short phrases are
  fine: `Latency to add before forwarding to the dependency.`, `How long should the fault be injected?`
- **Descriptions of target selection templates** (shown with the "Prefill query with" links) are short phrases without
  a full stop: `Find pods by cluster, namespace and deployment`.
- **Labels of target selection templates** name what the query is filled with, because they follow "Prefill query
  with:": `Cluster name`, not `By cluster name` or `Default`.
- **Error titles are titles**: short, no full stop: `Failed to start action`, `Process is required`. Put the
  explanation into the error's detail.
- **Error details written for users end with a full stop**: `Set either a PID or a process name.` A detail that passes
  on the text of a Go error, as `extension_kit.ToError` does, stays as it is.
- **Go error strings keep Go's convention**: lowercase, no full stop (`failed to list processes`), because they are
  joined into longer messages such as `title: detail`.
- **Quotation marks are straight double quotes**, as in the
  [Google developer documentation style guide](https://developers.google.com/style/quotation-marks): `Status is "ok".`,
  `The container uses the host network, and "Fail on host network" is turned on.` Single quotes only for a quote inside
  a quote, or when the quoted syntax needs them (a shell command, a query). Punctuation that isn't part of the quoted
  value goes outside the quotes: `Expected "200-399", got "500".` In Go, escape the quotes (`"Status is \"%s\""`) or
  use a raw string. In texts users read, prefer `\"%s\"` over `%q` when the value can contain backslashes, quotes or
  line breaks (such as Windows paths), because `%q` escapes them.
- **No backticks in labels, titles, option labels or error messages**: these are shown as plain text, so backticks
  appear as they are. Descriptions and hints are rendered as Markdown, where backticks format code.

## Tone

- **No "please" in hints, instructions and error details, and never "Please note"**: state the fact or the next step
  directly: `Reduce the number of requests or increase the duration.`, `Load tests run in the k6 extension …`. Keep
  "please" only when asking users for something that inconveniences them, such as contacting support (see "please" in
  the [Google word list](https://developers.google.com/style/word-list#please)).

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
