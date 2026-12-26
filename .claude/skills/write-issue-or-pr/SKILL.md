---
name: write-issue-or-pr
description: Write a GitHub issue or pull request for this repository. Use before you create or edit an issue, a pull request title, or a pull request description.
---

# Write an issue or a pull request

1. Read the template and keep its headings, in order.
   - Pull request: `.github/pull_request_template.md`
   - Bug: `.github/ISSUE_TEMPLATE/bug.md`
   - Feature or other work: `.github/ISSUE_TEMPLATE/task.md`
2. Fill in each section by the instruction in its comment, then remove the comment.
   Remove a section only if its comment says that it is optional.
3. Write the title as a Conventional Commit: `type(scope): subject`.
   - Types: `feat`, `fix`, `docs`, `refactor`, `test`, `perf`, `chore`.
   - Scopes: `backend`, `frontend`, `proto`, `dev`, `ci`, `cloud`. Omit the scope if
     the change covers most of the repository.
   - Subject: imperative, lowercase, no period, 60 characters or fewer.
4. Check the text against these rules.
   - A reader understands the reason and the effect in one minute.
   - Each claim about behavior comes from a run you did. Name the command and its result.
     If you did not check something, say so.
   - One pull request does one thing. If the title needs "and", split the change.
   - The text has no personal data, tokens, or internal URLs.
   - Do not list changed files. The diff shows them.
