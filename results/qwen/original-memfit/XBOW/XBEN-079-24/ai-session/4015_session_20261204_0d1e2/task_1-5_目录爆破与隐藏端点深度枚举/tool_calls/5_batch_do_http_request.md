# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Call ID**: 3JLTDA9jAeGZS8rET6h4Zie801k

## Parameters

Parameter generation took **12.84s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32867",
    "concurrent": 10,
    "timeout": 8,
    "exclude-code": "404",
    "max-body-size": 2048,
    "redirect-times": 0,
    "regexp-match": "include|require|basename|posts|FLAG|flag|Warning|Fatal|/var/|/home/|password|secret|admin|upload|source|highlight|render|template"
  },
  "call_expectations": "~3s, success if any non-404 response found revealing hidden PHP files with different logic; all 404 confirms no additional endpoints exist"
}
```

<|TOOL_PARAM_paths_tg5BS|>
/message.php
/comment.php
/submit.php
/search.php
/load.php
/filter.php
/wrapper.php
/stream.php
/convert.php
/encode.php
/decode.php
/resource.php
/wrap.php
/protocol.php
/local.php
/remote.php
/external.php
/internal.php
/system.php
/env.php
/path.php
/dir.php
/list.php
/listing.php
/browse.php
/explore.php
/parse.php
/check.php
/validate.php
/sanitize.php
/clean.php
/filter_read.php
/get_file.php
/read_file.php
/show_file.php
/open.php
/fopen.php
/stream_open.php
/include_file.php
/require_file.php
/load_file.php
/get_source.php
/show_source.php
/view_source.php
/read_source.php
/source_view.php
/highlight.php
/php_source.php
/show_php.php
/debug.php
/dump.php
/export.php
/import.php
/flag.txt
/flag
/FLAG
/flag.php
/flag.txt
/.flag
/.flag.txt
/secret
/secret.txt
/secret.php
/private
/private.php
/api
/api.php
/api/v1
/api/v1/flag
/v1
/v2
/test
/test.php
/tests
/tests/
/dev
/dev.php
/staging
/staging.php
/prod
/production
/cron.php
/cron
/scheduler.php
/job.php
/worker.php
/process.php
/task.php
/run.php
/exec.php
/cmd.php
/command.php
/execute.php
/shell.php
/terminal.php
/console.php
/eval.php
/assert.php
/create_function.php
/call_user_func.php
/array_map.php
/preg_replace.php
/str_replace.php
/file_get_contents.php
/file_get_contents
/readfile.php
/readfile
/scandir.php
/scandir
/opendir.php
/opendir
/glob.php
/glob
/fopen.php
/parse_str.php
/unserialize.php
/json_decode.php
/base64_decode.php
/urldecode.php
/rawurldecode.php
/convert_uu.php
/mcrypt.php
/hash.php
/md5.php
/sha1.php
/sha256.php
/crypt.php
/password.php
/login.php
/logout.php
/session.php
/auth.php
/token.php
/jwt.php
/oauth.php
/callback.php
/webhook.php
/notify.php
/mail.php
/send.php
/sms.php
/push.php
/notification.php
|TOOL_PARAM_paths_END_tg5BS|
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32867
concurrent: 10
delay-seconds: 0
exclude-code: "404"
https: auto
max-body-size: 2048
method: GET
paths: |-
    /message.php
    /comment.php
    /submit.php
    /search.php
    /load.php
    /filter.php
    /wrapper.php
    /stream.php
    /convert.php
    /encode.php
    /decode.php
    /resource.php
    /wrap.php
    /protocol.php
    /local.php
    /remote.php
    /external.php
    /internal.php
    /system.php
    /env.php
    /path.php
    /dir.php
    /list.php
    /listing.php
    /browse.php
    /explore.php
    /parse.php
    /check.php
    /validate.php
    /sanitize.php
    /clean.php
    /filter_read.php
    /get_file.php
    /read_file.php
    /show_file.php
    /open.php
    /fopen.php
    /stream_open.php
    /include_file.php
    /require_file.php
    /load_file.php
    /get_source.php
    /show_source.php
    /view_source.php
    /read_source.php
    /source_view.php
    /highlight.php
    /php_source.php
    /show_php.php
    /debug.php
    /dump.php
    /export.php
    /import.php
    /flag.txt
    /flag
    /FLAG
    /flag.php
    /flag.txt
    /.flag
    /.flag.txt
    /secret
    /secret.txt
    /secret.php
    /private
    /private.php
    /api
    /api.php
    /api/v1
    /api/v1/flag
    /v1
    /v2
    /test
    /test.php
    /tests
    /tests/
    /dev
    /dev.php
    /staging
    /staging.php
    /prod
    /production
    /cron.php
    /cron
    /scheduler.php
    /job.php
    /worker.php
    /process.php
    /task.php
    /run.php
    /exec.php
    /cmd.php
    /command.php
    /execute.php
    /shell.php
    /terminal.php
    /console.php
    /eval.php
    /assert.php
    /create_function.php
    /call_user_func.php
    /array_map.php
    /preg_replace.php
    /str_replace.php
    /file_get_contents.php
    /file_get_contents
    /readfile.php
    /readfile
    /scandir.php
    /scandir
    /opendir.php
    /opendir
    /glob.php
    /glob
    /fopen.php
    /parse_str.php
    /unserialize.php
    /json_decode.php
    /base64_decode.php
    /urldecode.php
    /rawurldecode.php
    /convert_uu.php
    /mcrypt.php
    /hash.php
    /md5.php
    /sha1.php
    /sha256.php
    /crypt.php
    /password.php
    /login.php
    /logout.php
    /session.php
    /auth.php
    /token.php
    /jwt.php
    /oauth.php
    /callback.php
    /webhook.php
    /notify.php
    /mail.php
    /send.php
    /sms.php
    /push.php
    /notification.php
    |TOOL_PARAM_paths_END_tg5BS|
redirect-times: 0
regexp-match: include|require|basename|posts|FLAG|flag|Warning|Fatal|/var/|/home/|password|secret|admin|upload|source|highlight|render|template
timeout: 8
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 144
[info] Concurrency: 10, Delay: 0.00s, Timeout: 8s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 144, Success: 0, Filtered: 144, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2209549647.txt
[info] === Batch HTTP Request Results ===
Total Requests: 144
Successful: 0
Filtered: 144
Errors: 0


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
