# jsonschema (patched copy)

A copy of [github.com/santhosh-tekuri/jsonschema/v6](https://github.com/santhosh-tekuri/jsonschema) v6.0.3, Apache-2.0 (see `LICENSE`), keeping its module path. Code imports the upstream path, and gavel's `go.mod` replaces it with this folder. A `replace` applies only to the module that declares it, so a module depending on gavel gets the patch with its own:

```
replace github.com/santhosh-tekuri/jsonschema/v6 => github.com/flanksource/gavel/third_party/jsonschema <version>
```

It differs from v6.0.3 only in:

- `validator.go`: the `propertyNames` and `contentSchema` errors take a copy of the instance location (`vd.instanceLocation()`), not the live `vd.vloc`, whose backing array the next item or property overwrites, so the error pointed at the wrong value ([#276](https://github.com/santhosh-tekuri/jsonschema/issues/276)). Both lines are marked `WORKAROUND(jsonschema-276)`;
- the upstream tests, which need the JSON-Schema-Test-Suite submodule, are left out.

Once a release fixes #276, require it, delete this folder and the replaces.
