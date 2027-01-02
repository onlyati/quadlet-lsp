# TODO: parser rework (#197)

Temporary note, delete it before the merge.

## Now: move the remaining syntax rules

Steps: rewrite as `var qsr0xx = Rule{...}`, move its line in `syntax.go` from
`checks` to `rules`, use `runRule` in the test but keep the test data.

- [x] qsr004, qsr011, qsr013, qsr018
- [ ] Check that another file exists (like qsr013): qsr006, qsr014, qsr017
- [ ] Compare properties in the unit (like qsr018): qsr019
- [ ] Check values (like qsr004): qsr005, qsr007, qsr008, qsr009, qsr010,
      qsr012, qsr015, qsr016, qsr020, qsr021, qsr022, qsr023, qsr024, qsr027
- [ ] Need an addition in the core first:
  - qsr001, qsr025, qsr026: report on the file, because there is no property
  - qsr001, qsr003: section headers are not in `workspace.File` yet
  - qsr002: `All` skips empty values, read `File.Properties` instead
- [ ] qsr011: ports of `.build` images are not known, it should be information

## Next: use the workspace elsewhere

- [ ] Keep the original text in `workspace.File` (hover displays it)
- [ ] One shared place to get the workspace, now only the syntax checker has it
- [ ] Go to definition (`Find`) and references (`ReferencesTo`)
- [ ] Completion: Image, Network, Pod, Volume, UserNS, and PublishPort with the
      same port lookup as qsr011
- [ ] Hover: Network, Pod, Volume
- [ ] `pullAll` command

Semantic tokens and formatting stay as they are, they need only the current
file.

## Before the merge

- [ ] Delete the old `checks` list, `ScanQadlet`, `FindItems`, `FindReferences`,
      `FindImageExposedPorts`, `ListQuadletFiles` and `pkg/parser`
- [ ] Merge `main`, update the docs and `CHANGELOG.md`

## Separate PRs

- #116 disable rule per line, #192 invalid section, #195 `*.quadlets` files
