# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~180s, fixed scmr import path + DCE/RPC over SMB for SYSTEM on 3 DCs","directly_call_identifier":"scm_psexec_v2_corrected_svcctl","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\nmkdir -p /tmp/loot/psexec_scm\npython3 - \u003c\u003c'PY'\nimport sys, os, hashlib, io, time\nsys.path.insert(0, '/home/djx/.local/lib/python3.8/site-packages')\n\n# Verify scmr module structure first\nimport impacket.dcerpc.v5.scmr as scmr_mod\nprint('=== scmr module attrs ===', flush=True)\nfor a in sorted(dir(scmr_mod)):\n    if not a.startswith('_') and callable(getattr(scmr_mod, a)):\n        print(f'  {a}', flush=True)\nprint('MSRPC_UUID_SCMR:', getattr(scmr_mod, 'MSRPC_UUID_SCMR', None), flush=True)\nPY\n","shell":"","timeout":30}}
```

