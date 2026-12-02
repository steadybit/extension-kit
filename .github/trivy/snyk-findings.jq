# Applies the Trivy ignore file and the ignore-unfixed-os policy to the JSON output of `snyk test` /
# `snyk container test`, so a repository keeps one ignore file (.trivyignore.yml) for both scanners.
#
# Used by .github/workflows/reusable-cve-scan.yml (input: snyk).
#
# Arguments:
#   $ignores     active (not expired) entries of the Trivy ignore file: [{id, statement}]
#   $severities  severities to report, lower case: ["critical", "high"]
#   $unfixed_os  apply the ignore-unfixed-os policy
#
# An ignore entry matches a Snyk finding by its Snyk issue ID (SNYK-…) or by any of its identifiers except CWEs
# (CVE-…, GHSA-…, …). The `paths` and `purls` restrictions of an entry are not applied to Snyk findings.
#
# Output: {findings: [...], ignored: [...], matched_ignore_ids: [...]}. matched_ignore_ids leaves out entries that only
# matched findings the policy covers, like the stale-entry check does for Trivy.

# `snyk test --all-projects` emits an array, a single project or `snyk container test` an object; application
# findings of a container (jars, package.json) are nested under .applications.
def projects: (if type == "array" then .[] else . end) | (., .applications[]?);

def finding_ids: [.id] + [(.identifiers // {}) | to_entries[] | select(.key != "CWE") | .value[]?];

# Keep in sync with .github/trivy/ignore-unfixed-os.rego: Debian/Ubuntu OS packages without a fix, up to HIGH.
def unfixed_os:
  ((.packageManager // "") | test("^(debian|ubuntu)"))
  and (((.fixedIn // []) | length) == 0)
  and .severity != "critical";

[
  projects
  | (.displayTargetFile // (if .packageManager then "OS packages (\(.packageManager))" else .path // "" end)) as $target
  | .vulnerabilities[]?
  | select(.type != "license")
  | select(.severity as $s | $severities | index($s))
  | finding_ids as $ids
  | {
      id,
      severity,
      title,
      packageName,
      version,
      fixedIn: (.fixedIn // []),
      target: $target,
      cves: [(.identifiers.CVE // [])[], (.identifiers.GHSA // [])[]],
      ignoredBy: (
        if $unfixed_os and unfixed_os then {source: "ignore-unfixed-os policy", statement: "no fix available"}
        else ([$ignores[] | select(.id as $i | $ids | index($i))] | first
              | if . then {source: "ignore file", id, statement: (.statement // "")} else null end)
        end
      )
    }
]
| unique_by([.id, .packageName, .version, .target])
| {
    findings: map(select(.ignoredBy == null)),
    ignored: map(select(.ignoredBy != null)),
    matched_ignore_ids: [.[] | select(.ignoredBy.source == "ignore file") | .ignoredBy.id] | unique
  }
