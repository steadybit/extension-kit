# Splits the findings of a Trivy image scan (JSON output) into those a rebuild of the image fixes and the rest.
#
# Used by .github/workflows/reusable-cve-scan.yml (input: rebuild_fixable_os).
#
# A rebuild only helps for OS packages (apk/apt) with a fixed version: the package upgrade in the Dockerfile picks
# up the fix. OS packages without a fix, Go modules, the Go stdlib and pinned prebuilt binaries need a person or a
# bump PR. Findings suppressed by the ignore file or policy are in .ExperimentalModifiedFindings, not counted here.
#
# Output: {fixable: [...], other: [...]}, each entry {id, target, class, package, installed, fixed}.

[.Results[]? | .Target as $target | .Class as $class | .Vulnerabilities[]?
  | {id: .VulnerabilityID, target: $target, class: $class, package: .PkgName, installed: .InstalledVersion,
     fixed: (.FixedVersion // "")}]
| {
    fixable: map(select(.class == "os-pkgs" and .fixed != "")),
    other: map(select((.class == "os-pkgs" and .fixed != "") | not))
  }
