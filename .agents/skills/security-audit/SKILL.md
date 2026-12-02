---
name: security-audit
description: Threat-model and audit cdd-lint, a commit range or a PR for exploitable behaviour. Covers the surfaces a code-analysis CLI actually has, being a hostile repository under analysis, the cdd.config.yaml file and the report output path, the git subprocess, the installed pre-commit hook and Claude Code settings hook, the Tree-sitter parsers run through cgo, the agent event on stdin, the CI and release workflows and the module dependencies. Reproduces with canaries in a disposable directory and reports findings by severity. Use for a dedicated security review, or when a change touches internal/git, internal/githook, internal/agenthook, internal/atomicfile, config loading, path resolution or a workflow.
metadata:
  author: Jonas Alessi
  reference: Entry point for the security-audit mode of the pipeline skill from the same set
  version: a1f89ff
---

# Security audit

This skill is an entry point. The procedure lives in the `pipeline` skill,
so that the project profile is built before the audit starts.

Run the `pipeline` skill with the arguments `security-audit` followed by
the scope you were given: a PR number, a commit range, or nothing for the
whole repository.

Do not audit from this file, and do not read the procedure directly
without the pipeline: the audit needs the profile from pipeline Step 0.
