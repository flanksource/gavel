# jsonschema (patched copy)

A copy of [github.com/santhosh-tekuri/jsonschema/v6](https://github.com/santhosh-tekuri/jsonschema) v6.0.3, Apache-2.0 (see `LICENSE`), imported as `github.com/flanksource/gavel/third_party/jsonschema` so the patch reaches every module that depends on gavel (a `replace` directive would not).

It differs from v6.0.3 only in:

- the `kind` import path, rewritten to this package's;
- `validator.go`: the `propertyNames` and `contentSchema` errors take a copy of the instance location (`vd.instanceLocation()`), not the live `vd.vloc`, whose backing array the next item or property overwrites, so the error pointed at the wrong value ([#276](https://github.com/santhosh-tekuri/jsonschema/issues/276)). Both lines are marked `WORKAROUND(jsonschema-276)`;
- the upstream tests, which need the JSON-Schema-Test-Suite submodule, are left out.

Once a release fixes #276, import the upstream module again and delete this folder.
