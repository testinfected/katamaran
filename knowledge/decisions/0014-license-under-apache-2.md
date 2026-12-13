---
type: Decision
title: "ADR-0014: License under Apache 2.0"
description: "Katamaran is licensed under the Apache License 2.0, like Kubernetes, controller-runtime and KubeVela, for its patent grant and contribution terms, with a NOTICE file naming the copyright holder, no contributor agreement and no file headers."
tags: [adr, license]
generated: { by: agent/claude, at: "2026-12-13T21:08:51Z" }
status: draft
---

## Context

Katamaran needs a license before its code is published. The GitHub
repository was created with the BSD 3-Clause license.

Katamaran sits in the Kubernetes ecosystem: it depends on
`controller-runtime`, `controller-tools` and the `k8s.io` modules, and it is
compared with KubeVela ([ADR-0003](0003-clean-slate-oam-runtime.md)). These
projects, and most projects of the CNCF, are under the Apache License 2.0,
which the CNCF requires of the projects it hosts.

The options considered:

- **BSD 3-Clause**: short and permissive. Keep the copyright notice, no
  warranty, and don't use the authors' names to promote a derived work. It
  says nothing about patents or about the terms of a contribution, and is
  compatible with both GPLv2 and GPLv3.
- **Apache 2.0**: as permissive, longer. Each contributor grants a license to
  the patents their contribution uses, and loses it by suing over patents in
  the project. A contribution is under the same license unless its author
  says otherwise, so no contributor agreement is needed. Changed files must
  say so, a `NOTICE` file, if there is one, must be kept, and no right to the
  project's trademarks is granted. It is compatible with GPLv3 only.
- **MIT**: as short as BSD 3-Clause, with the same gaps.

## Decision

We will license Katamaran under the **Apache License 2.0**:

- `LICENSE` at the root of the repository holds the text of the license,
  unchanged, in place of the BSD 3-Clause license of the first commit.
- The copyright of a contribution stays with its author, and there is no
  contributor license agreement: the license's own contribution clause
  covers what is contributed.
- A `NOTICE` file at the root names the copyright holder of the project, as
  the Apache Software Foundation does: `LICENSE` stays the canonical text,
  and section 4(d) of the license makes whoever redistributes Katamaran keep
  the `NOTICE` file.
- Source files carry no license header.
- Code adapted from another project keeps its license header and says that
  it was changed, as the Apache License requires of code under it.

## Consequences

- Users and contributors get an explicit patent license, and companies in
  the ecosystem can adopt and contribute under the license they already
  approve.
- Katamaran's license matches those of its dependencies and of the projects
  it is compared with, and leaves a donation to the CNCF possible.
- Every copy of Katamaran carries its copyright holder, through the `NOTICE`
  file.
- Katamaran can't be combined into GPLv2-only software.
- The license is longer to read than BSD 3-Clause.

## Open questions

- Whether source files get an SPDX header, `SPDX-License-Identifier:
  Apache-2.0`, once there are outside contributors.
