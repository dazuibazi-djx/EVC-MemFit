# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for u in 'https://md5decrypt.net/en/Api/api.php?hash=7d39307ae824e70052c0aa16816a9b16\u0026hash_type=md5\u0026email=test@example.com\u0026code=free' 'https://hashtoolkit.com/reverse-hash/?hash=7d39307ae824e70052c0aa16816a9b16' 'https://www.onlinehashcrack.com/search.php?searchHash=7d39307ae824e70052c0aa16816a9b16'; do echo \"== $u\"; curl -sL --max-time 25 \"$u\" | grep -oiE '(password|crack)[^\u003c\u003e]{0,80}|decrypted[^\u003c\u003e]{0,100}' | head -5; done","timeout":120},"identifier":"try_online_hash_sites"}
```

