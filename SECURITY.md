# Security policy

## Supported versions

The newest minor version of the current major version gets security fixes.

## Reporting a vulnerability

Please do not open a public issue for a vulnerability. Use GitHub's private
vulnerability reporting ("Security" tab of the repository, "Report a vulnerability"),
and describe what you found and how to reproduce it with an invented file: **never attach
real GDV data**, which holds personal data; a file made with `./dev.sh fixtures` or a
minimal hand-made record is enough.

You get an answer within a few days. A fix is released as a patch version, and the report
is credited unless you prefer not.

## What counts

Reading is meant to be safe on hostile input: a crash, an endless loop, memory that grows
without bound on a file of limited size, and a leak of record content into an error,
a log line, a finding or `fmt` output (the library promises to name line, record type and
field only) are all vulnerabilities.
