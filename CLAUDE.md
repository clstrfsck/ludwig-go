<commenting_guidelines>
Treat comments as a last resort. Write self-documenting code using clear naming and structure instead of inline explanations, and prefer zero comments over redundant ones.

Comment ONLY in these two cases:
1. Public interfaces: Concise docstrings/doc-comments on exported types, functions, and methods defining their contract, non-obvious inputs/outputs, or error conditions.
2. Tactical clarity: Brief inline comments explaining *why* a non-obvious decision exists in the code's current state (e.g., performance tricks, subtle concurrency invariants, complex regexes, or external API quirks).

NEVER write:
- Comments narrating *what* the code is doing (e.g., "// Initialize variables", "// Loop through items").
- Section dividers or step-by-step markers (e.g., "// Step 1: Validate input").
- Docstrings on trivial, private, or self-explanatory helper functions.
- Conversational or diff-style comments (e.g., "// Added error handling here", "// Updated logic").
- References to external tracking or version control history, including Jira/issue tickets, PR numbers, commit hashes, author names, or dates. Explain the invariant or constraint directly in the comment; leave change history to git.
</commenting_guidelines>
