# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, inspect hRCreateServiceW source signature, fix lpdwTagId=NDR pointer","directly_call_identifier":"scmr_hR_signature_int_fix","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\npython3 - \u003c\u003c'PY'\nimport sys, inspect\nsys.path.insert(0, '/home/djx/.local/lib/python3.8/site-packages')\nfrom impacket.dcerpc.v5 import scmr\n\n# 看 hRCreateServiceW 的源码签名\nprint('=== hRCreateServiceW source ===')\nprint(inspect.getsource(scmr.hRCreateServiceW))\nprint('\\n=== hRStartServiceW source ===')\nprint(inspect.getsource(scmr.hRStartServiceW))\nprint('\\n=== hROpenSCManagerW source ===')\nprint(inspect.getsource(scmr.hROpenSCManagerW))\nPY\n","timeout":30}}
```

