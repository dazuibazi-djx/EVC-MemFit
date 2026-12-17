# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, find readable Struts config or JAR to confirm version","directly_call_identifier":"check_tomcat_readable_dirs","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== Tomcat temp ==='; ls -la /usr/local/tomcat/temp/ 2\u003e/dev/null; echo '=== Tomcat conf ==='; ls -la /usr/local/tomcat/conf/ 2\u003e/dev/null; echo '=== Tomcat webapps recursive ==='; find /usr/local/tomcat/webapps -maxdepth 3 2\u003e/dev/null; echo '=== Check perms ==='; stat /usr/local/tomcat/conf/ 2\u003e/dev/null; echo '=== Try catalina.out ==='; head -50 /usr/local/tomcat/logs/catalina.out 2\u003e/dev/null; echo '=== Try any log ==='; ls /usr/local/tomcat/logs/ 2\u003e/dev/null","timeout":10}}
```

