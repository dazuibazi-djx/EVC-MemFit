# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"# Decisive: maybe welcome uses Template on the name only when it parses - try name='Welcome{% if 1 %}X{% endif %}' shows raw; check preferences page shows name via template var? Also try step1 with name containing django VARIABLE that resolves: user.is_authenticated\nbash /tmp/one.sh 12 '{{ user.username }}'\ngrep -o 'Welcome, [^\u003c]*' /tmp/oh_12.html | head -1\n# try session context var\nbash /tmp/one.sh 13 '{{ session.name }}'\ngrep -o 'Welcome, [^\u003c]*' /tmp/oh_13.html | head -1"},"identifier":"test_welcome_template_brute"}
```

