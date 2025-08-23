Objective: Ensure docs comply with the Docs Guard workflow by using "cf-go" or including the command legend.

Steps:
1) Scan README.md and docs/**/*.md for bare "\bcf\s" occurrences not part of "cf-go".
2) If legend block is missing in README.md, propose inserting the 3-line legend used in README.md examples.
3) Otherwise, propose minimal edits to replace ambiguous "cf " with "cf-go " in examples, preserving accuracy.
4) Provide a single unified diff with the smallest necessary changes. Do not introduce unrelated edits.

Output:
- Short summary of findings
- Unified diff blocks for files to change
- No extra commentary beyond what’s necessary to review the patch
