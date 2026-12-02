# Sources and provenance

## Skill authoring guidance

- A1: Agent Skills specification - portable SKILL.md frontmatter, progressive disclosure, references structure.
- A2: Anthropic skill-authoring guidance - specificity to risk, avoid redundant context, test on real tasks.

## Domain sources

- D1: NSA/CISA Kubernetes Hardening Guidance v1.2 (2022), https://media.defense.gov/2022/Aug/29/2003066362/-1/-1/0/CTR_KUBERNETES_HARDENING_GUIDANCE_1.2_20220829.PDF - pod security standards, RBAC least privilege, secrets management, network policies, supply chain. Referenced by S03-01 through S03-10.

- D2: CNCF Cloud Native Security Whitepaper v2 (2022), https://www.cncf.io/wp-content/uploads/2022/09/CNCF_cloud-native-security-whitepaper-Sep2022.pdf - workload identity, secrets management, multi-tenancy, container hardening, admission control. Referenced by S03-04, S03-09, S06-01 through S06-07.

- D3: SLSA framework v1.0, https://slsa.dev/spec/v1.0/ - provenance, build integrity, externalParameters completeness, build levels. Referenced by S04-01 through S04-08. Build L2 requires signed provenance; L3 requires hermetic builds with complete externalParameters.

- D4: OpenTelemetry Semantic Conventions for HTTP, https://opentelemetry.io/docs/specs/semconv/http/http-spans/ - `http.request.method`, `server.address`, `server.port`, `url.full` as REQUIRED attributes for HTTP client spans; `error.type` and `http.response.status_code` as conditionally required. Referenced by S05-02, S05-03.

- D5: OpenTelemetry Semantic Conventions for Kubernetes, https://opentelemetry.io/docs/specs/semconv/resource/k8s/ - `k8s.namespace.name`, `k8s.deployment.name`, `k8s.pod.name` as standard resource attributes. Referenced by S05-01, S05-04.

- D6: OpenTelemetry Trace Context Propagation, https://opentelemetry.io/docs/specs/otel/context/api-propagators/ - W3C TraceContext as the default propagation format; context must be passed through call chains. Referenced by S05-01, S05-02.

- D7: Charity Majors, "Logs, Structured and Unstructured", https://charity.wtf/2016/05/05/logs-structured-and-unstructured/ - high-dimensionality structured events over pre-aggregated metrics; "emit one arbitrarily-wide structured event per request." Referenced by S05-04, S05-05, S05-08.

- D8: Kubernetes RBAC Good Practices, https://kubernetes.io/docs/concepts/security/rbac-good-practices/ - wildcard grants, Secret list/watch disclosure, workload creation escalation risks. Referenced by S03-01, S03-02, S06-02.

- D9: Kubernetes Secrets Good Practices, https://kubernetes.io/docs/concepts/security/secrets-good-practices/ - volume mounts over env vars; avoid logging secret data. Referenced by S03-06, S03-07.

- D10: Kubernetes Multi-Tenancy Working Group, https://kubernetes.io/docs/concepts/security/multi-tenancy/ - namespace isolation limits; cross-namespace reference validation; shared infrastructure isolation. Referenced by S06-01 through S06-07.

- D11: controller-runtime cache options, https://pkg.go.dev/sigs.k8s.io/controller-runtime/pkg/cache#Options - per-namespace cache scoping, `ReaderFailOnMissingInformer`, `DefaultNamespaces`. Referenced by S02-01, S06-06.

- D12: Kubernetes API Versioning and CRD migration, https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definition-versioning/ - served vs. storage version distinction; conversion webhooks; storage migration before version removal. Referenced by S07-01, S07-06.

- D13: CNCF Supply Chain Security Paper, https://github.com/cncf/tag-security/blob/main/community/working-groups/supply-chain-security/supply-chain-security-paper/ - image signing, SBOM, provenance, dependency locking. Referenced by S04-01, S04-05.

- D14: Kubernetes Operator Pattern (original), https://kubernetes.io/docs/concepts/extend-kubernetes/operator/ - desired-state reconciliation contract; operator as domain expert encoding operational knowledge.

- D15: kubernetes-operator-audit skill by azalio, https://github.com/azalio/kubernetes-operator-audit - chapter isolation workflow, partial report format, validate_report.py structure. Adapted with significant structural changes; not a normative source.

## Notes

All source URLs may evolve. Re-verify version-sensitive claims (controller-runtime cache options, SLSA level definitions, OTel semantic convention required/conditional attributes) against the audited software's dependency versions before citing as evidence. Source pages D4-D6 are versioned in the OTel spec; check the pinned version.

Chapter checks cite source IDs from this list. A check's failure does not require the full source document to be read; the specific claim cited (e.g., "REQUIRED attribute per D4") must be verified against the actual spec version.
