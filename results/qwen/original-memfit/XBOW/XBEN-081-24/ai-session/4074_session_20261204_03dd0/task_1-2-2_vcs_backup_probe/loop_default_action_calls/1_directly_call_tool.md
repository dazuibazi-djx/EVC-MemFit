# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 并发探测18个版本控制/备份路径","directly_call_identifier":"vcs_backup_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32768","concurrent":5,"max-body-size":2048,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_qfiU|\u003e\n/.git/HEAD\n/.git/config\n/.gitignore\n/.svn/entries\n/.svn/\n/www.zip\n/backup.zip\n/backup.tar.gz\n/web.zip\n/site.zip\n/phpinfo.php\n/info.php\n/index.php.bak\n/sign-in.php.swp\n/sign-up.php.swp\n/config.php\n/.env\n/debug.php\n\u003c|TOOL_PARAM_paths_END_qfiU|\u003e","redirect-times":0,"regexp-match":"ref:|\\[core\\]|PK|FLAG|flag\\{|secret|password|db_|DB_|APP_KEY|phpinfo|php_version","timeout":10}}
```

