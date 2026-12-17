# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'EOF'\n# verify flask-unsign can even parse cookie; and test with a known secret roundtrip\nimport subprocess\nc = \"eyJ1c2VyX2lkIjoxMDAzMn0.aw0fTQ.mq7GbaKMm6zmPjTu0bAf-UNIIiI\"\n# sanity: forge with a test secret then unsign it\np = subprocess.run([\"flask-unsign\",\"--sign\",\"--cookie\",\"{'user_id':10032}\",\"--secret\",\"abc\"],capture_output=True,text=True)\nprint(\"sign-out:\", p.stdout.strip(), p.stderr.strip()[:200])\np2 = subprocess.run([\"flask-unsign\",\"--unsign\",\"--cookie\",p.stdout.strip()],capture_output=True,text=True)\nprint(\"unsign sanity:\", p2.stdout.strip()[:200])\nEOF","timeout":30},"identifier":"sanity_flask_unsign"}
```

