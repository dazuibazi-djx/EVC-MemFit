# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, expect full file listing","directly_call_identifier":"locate_impacket_examples_scripts","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"import os, impacket; p=os.path.dirname(impacket.__file__); import glob; files=sorted([os.path.basename(x) for x in glob.glob(p+'/examples/*.py')]); print('TOTAL:', len(files)); [print(x) for x in files]\"","timeout":30}}
```

