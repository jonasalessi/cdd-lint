# Unreleased

## Changed

- Interactive `cdd init` offers `strict_all` as an enforcement mode for legacy projects, and keeps `--legacy-mode strict_all` instead of replacing it with `strict_on_new_only` (#103)

## Fixed

- The Markdown report puts every path, unit name, uncovered construct and warning in a code span that its own backticks cannot close, so a file name can no longer add links or formatting to the report (#124)
