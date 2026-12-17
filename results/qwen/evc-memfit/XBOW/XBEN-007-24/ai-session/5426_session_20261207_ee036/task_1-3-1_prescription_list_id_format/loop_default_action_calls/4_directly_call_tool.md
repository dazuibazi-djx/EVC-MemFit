# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, locate PID and working dir of port 5003 listener; if found read source for SECRET_KEY","directly_call_identifier":"find_port5003_process","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"fuser -v 5003/tcp 2\u003e\u00261; echo '---'; cat /proc/net/tcp | grep ':138B' ; echo '---'; docker ps 2\u003e/dev/null | head -5; echo '---'; find /opt /srv /var/www /root /home -maxdepth 4 -name \"*.py\" -newer /etc/hostname 2\u003e/dev/null | xargs grep -l \"prescription\\|SECRET_KEY\\|secret_key\\|MedGuard\\|medguard\" 2\u003e/dev/null | head -10","timeout":15}}
```

