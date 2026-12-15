package engine

// Hand-written JSON Schemas of the ops. They use a small subset of JSON
// Schema (type, properties, required, enum, items, additionalProperties and
// $ref into $defs) that tests check against real inputs and outputs.
// Descriptions say what an agent needs to know; Doc on each Op says the rest.

const diagnosticDef = `"diagnostic":{"type":"object","required":["code","severity","span","message"],"properties":{` +
	`"code":{"type":"string"},"severity":{"type":"string","enum":["error","warning"]},"path":{"type":"string"},` +
	`"span":{"type":"object","required":["start","end","line","col","endLine","endCol"],"properties":{"start":{"type":"integer"},"end":{"type":"integer"},"line":{"type":"integer"},"col":{"type":"integer"},"endLine":{"type":"integer"},"endCol":{"type":"integer"}}},` +
	`"message":{"type":"string"},"expected":{"type":"string"},"found":{"type":"string"},"legal":{"type":"array","items":{"type":"string"}},` +
	`"fix":{"type":"object","required":["kind"],"properties":{"kind":{"type":"string"},"message":{"type":"string"},"prop":{"type":"string"},"suggestion":{"type":"string"},` +
	`"edits":{"type":"array","items":{"type":"object","required":["start","end","text"],"properties":{"start":{"type":"integer"},"end":{"type":"integer"},"text":{"type":"string"}}}}}}}}`

const entryDef = `"entry":{"type":"object","required":["path","kind","summary"],"properties":{"path":{"type":"string"},"kind":{"type":"string"},"id":{"type":"string"},"type":{"type":"string"},"summary":{"type":"string"}}}`

// envelopeProps are the fields of every response.
const envelopeProps = `"ok":{"type":"boolean","description":"the op ran and the file is free of errors"},` +
	`"sourceHash":{"type":"string","description":"hash of the file on disk; pass it as ifHash to a later mutation"},` +
	`"diagnostics":{"type":"array","items":{"$ref":"#/$defs/diagnostic"}},` +
	`"skipped":{"type":"array","items":{"type":"string"},"description":"checking that did not happen because of errors: types (the type pass did not run) or types-partial (it skipped the parts with structure errors)"}`

func output(defs, required, props string) string {
	return `{"type":"object","required":["ok","diagnostics"` + required + `],"properties":{` + envelopeProps + props + `},"$defs":{` + diagnosticDef + defs + `}}`
}

const fileProp = `"file":{"type":"string","description":"path relative to the project root; optional if the project has exactly one .keel file with an App"}`

func input(required, props string) string {
	return `{"type":"object","required":[` + required + `],"additionalProperties":false,"properties":{` + props + `}}`
}

const (
	dryRunProp = `"dryRun":{"type":"boolean","description":"check and report, write nothing; the result carries the would-be source"}`
	ifHashProp = `"ifHash":{"type":"string","description":"the sourceHash you last saw; the op fails with K0001 if the file changed"}`
	posProp    = `"position":{"type":"string","description":"first, last (default), before:<path> or after:<path>"}`
)

var (
	checkInputSchema  = input(``, fileProp)
	checkOutputSchema = output(``, `,"counts"`, `,"counts":{"type":"object","required":["error","warning"],"properties":{"error":{"type":"integer"},"warning":{"type":"integer"}}}`)

	schemaInputSchema  = input(``, `"kind":{"type":"string","description":"one kind, or \"file\""},"diagnostics":{"type":"boolean","description":"the catalogue of diagnostic codes instead of the schema"}`)
	schemaOutputSchema = output(`,"catalogueEntry":{"type":"object","required":["code","severity","title"],"properties":{"code":{"type":"string"},"severity":{"type":"string"},"title":{"type":"string"}}}`, ``,
		`,"schema":{"type":"object","description":"one JSON document; the whole schema has a tokens member: the keys of the theme in scope per category"},"catalogue":{"type":"array","items":{"$ref":"#/$defs/catalogueEntry"}}`)

	outlineInputSchema = input(``, fileProp+`,"path":{"type":"string","description":"start here instead of at the file"},`+
		`"depth":{"type":"integer","description":"levels to show, the start node is level 1 (default 3)"},"limit":{"type":"integer","description":"maximum entries (default 200)"}`)
	outlineOutputSchema = output(`,`+entryDef, `,"entries","truncated"`, `,"entries":{"type":"array","items":{"$ref":"#/$defs/entry"}},"truncated":{"type":"boolean"}`)

	inspectInputSchema  = input(`"path"`, fileProp+`,"path":{"type":"string"}`)
	inspectOutputSchema = output(``, `,"path","kind","props","children","span","source"`,
		`,"path":{"type":"string"},"kind":{"type":"string"},"id":{"type":"string"},`+
			`"props":{"type":"object","description":"each prop's value as written"},`+
			`"missing":{"type":"array","items":{"type":"object","required":["key","type","required"],"properties":{"key":{"type":"string"},"type":{"type":"string"},"required":{"type":"boolean"}}}},`+
			`"type":{"type":"string"},"deps":{"type":"array","items":{"type":"string"}},"children":{"type":"array","items":{"type":"string"}},`+
			`"span":{"$ref":"#/$defs/diagnostic/properties/span"},"source":{"type":"string"}`)

	patchInputSchema = input(`"path","form"`, fileProp+`,"path":{"type":"string","description":"the node to replace, or a prop that is not set yet"},`+
		`"form":{"type":"string","description":"exactly one node, as Keel source"},`+dryRunProp+`,`+ifHashProp)
	insertInputSchema = input(`"parent","form"`, fileProp+`,"parent":{"type":"string","description":"path of the parent; \"\" is the file level"},`+posProp+`,`+
		`"form":{"type":"string","description":"exactly one node, as Keel source"},`+dryRunProp+`,`+ifHashProp)
	removeInputSchema = input(`"path"`, fileProp+`,"path":{"type":"string"},`+dryRunProp+`,`+ifHashProp)
	moveInputSchema   = input(`"path","to"`, fileProp+`,"path":{"type":"string"},"to":{"type":"string","description":"path of the new parent; \"\" is the file level"},`+posProp+`,`+dryRunProp+`,`+ifHashProp)
	writeInputSchema  = input(`"file","source"`, `"file":{"type":"string"},"source":{"type":"string","description":"the whole file as Keel source"},`+dryRunProp+`,`+ifHashProp+
		`,"overwrite":{"type":"boolean","description":"replace an existing file without ifHash"}`)

	mutationOutputSchema = output(`,`+entryDef, `,"applied","outline"`,
		`,"applied":{"type":"boolean","description":"the file on disk changed"},"newHash":{"type":"string"},`+
			`"outline":{"type":"array","items":{"$ref":"#/$defs/entry"},"description":"the edited node and its children"},`+
			`"source":{"type":"string","description":"the would-be file, with dryRun"},`+
			`"diagnosticsOf":{"type":"string","enum":["result","input","disk"],"description":"what the diagnostics describe: the file as it would be after the edit, the submitted text, or the file on disk"}`)

	fixInputSchema = input(``, fileProp+`,"codes":{"type":"array","items":{"type":"string"},"description":"fix only diagnostics with these codes"},`+
		`"path":{"type":"string","description":"fix only diagnostics at this node and below"},`+dryRunProp+`,`+ifHashProp)
	fixOutputSchema = output(`,`+entryDef, `,"applied","outline","fixes"`,
		`,"applied":{"type":"boolean"},"newHash":{"type":"string"},"outline":{"type":"array","items":{"$ref":"#/$defs/entry"}},`+
			`"source":{"type":"string","description":"the file with the fixes applied, with dryRun or when errors remain"},`+
			`"diagnosticsOf":{"type":"string","enum":["result","input","disk"]},`+
			`"fixes":{"type":"array","items":{"type":"object","required":["round","code","message"],"properties":{"round":{"type":"integer"},"code":{"type":"string"},"path":{"type":"string"},"message":{"type":"string"}}}}`)

	fmtInputSchema  = input(``, fileProp+`,"source":{"type":"string","description":"source text to format instead of a file"}`)
	fmtOutputSchema = output(``, `,"changed"`, `,"file":{"type":"string","description":"the file that was formatted"},"source":{"type":"string"},"changed":{"type":"boolean"}`)

	renderInputSchema  = input(``, fileProp+`,"path":{"type":"string"}`)
	renderOutputSchema = output(``, ``, `,"path":{"type":"string"},"html":{"type":"string"}`)

	buildInputSchema  = input(``, fileProp+`,"outDir":{"type":"string","description":"output directory (default dist)"}`)
	buildOutputSchema = output(``, `,"files"`, `,"files":{"type":"array","items":{"type":"object","required":["path","bytes"],"properties":{"path":{"type":"string"},"bytes":{"type":"integer"}}}}`)
)
