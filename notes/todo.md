# TODO

- [] create extensive documentation for the APIs/functions that are NOT internal. this maybe used by clients/consumers of this service.
- [] create documentation for the APIs/functions that are internal.
- [] breakdown the code from a single, huge-ass `main.go` into smaller files which contain similar stuff. one idea is to sweep all the JSON parsing code to a helper fn. same for responses w/ errors or JSON - maybe even two helpers, one for each.
- [] the internal package mostly contains generated code + some hand-written wrappers for auth. this is already quite cleanly organized, but still have a look and improve it if needed.

