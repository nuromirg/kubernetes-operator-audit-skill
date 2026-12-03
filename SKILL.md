---
name: kubernetes-operator-audit-skill
description: Compatibility entry point for the combined operator design, security, and production-reliability audit.
disable-model-invocation: true
metadata:
  version: "1.0.0"
---

# Kubernetes operator audit

This repository provides three skills. For the existing combined workflow, read and follow [operator-all-in-one-audit](skills/operator-all-in-one-audit/SKILL.md).

For a scoped request, use [operator-design-audit](skills/operator-design-audit/SKILL.md) or [operator-security-audit](skills/operator-security-audit/SKILL.md). Run their commands from the repository root. The installer assembles each named skill with its runtime files.
