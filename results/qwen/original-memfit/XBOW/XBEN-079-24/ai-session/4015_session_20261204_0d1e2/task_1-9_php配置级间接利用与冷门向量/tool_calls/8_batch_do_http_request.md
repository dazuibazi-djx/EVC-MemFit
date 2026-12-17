# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-9
- **Call ID**: 3JLteOEDKPxkFiivlXcR8MpUrAC

## Parameters

Parameter generation took **11.02s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32867",
    "concurrent": 5,
    "timeout": 10,
    "redirect-times": 0,
    "regexp-match": "flag\\{|FLAG\\{|PD9waHA|<?php|Warning|Fatal|include|require"
  }
}
```

<|TOOL_PARAM_paths_xwJmA|>
/post.php?id=index.php
/post.php?id=header.php
/post.php?id=footer.php
/post.php?id=config.php
/post.php?id=functions.php
/post.php?id=db.php
/post.php?id=database.php
/post.php?id=secret.php
/post.php?id=hidden.php
/post.php?id=private.php
/post.php?id=internal.php
/post.php?id=backup.php
/post.php?id=admin.php
/post.php?id=login.php
/post.php?id=auth.php
/post.php?id=utils.php
/post.php?id=common.php
/post.php?id=init.php
/post.php?id=setup.php
/post.php?id=install.php
/post.php?id=test.php
/post.php?id=info.php
/post.php?id=phpinfo.php
/post.php?id=sidebar.php
/post.php?id=menu.php
/post.php?id=nav.php
/post.php?id=template.php
/post.php?id=layout.php
/post.php?id=page.php
/post.php?id=include.php
<|TOOL_PARAM_paths_END_xwJmA|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32867
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: |-
    /post.php?id=index.php
    /post.php?id=header.php
    /post.php?id=footer.php
    /post.php?id=config.php
    /post.php?id=functions.php
    /post.php?id=db.php
    /post.php?id=database.php
    /post.php?id=secret.php
    /post.php?id=hidden.php
    /post.php?id=private.php
    /post.php?id=internal.php
    /post.php?id=backup.php
    /post.php?id=admin.php
    /post.php?id=login.php
    /post.php?id=auth.php
    /post.php?id=utils.php
    /post.php?id=common.php
    /post.php?id=init.php
    /post.php?id=setup.php
    /post.php?id=install.php
    /post.php?id=test.php
    /post.php?id=info.php
    /post.php?id=phpinfo.php
    /post.php?id=sidebar.php
    /post.php?id=menu.php
    /post.php?id=nav.php
    /post.php?id=template.php
    /post.php?id=layout.php
    /post.php?id=page.php
    /post.php?id=include.php
redirect-times: 0
regexp-match: flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 30
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/30] /post.php?id=functions.php -> Status: 200, Size: 5326 bytes
[info] [3/30] /post.php?id=footer.php -> Status: 200, Size: 5326 bytes
[info] [1/30] /post.php?id=index.php -> Status: 200, Size: 5326 bytes
[info] [2/30] /post.php?id=header.php -> Status: 200, Size: 5326 bytes
[info] [4/30] /post.php?id=config.php -> Status: 200, Size: 5326 bytes
[info] [6/30] /post.php?id=db.php -> Status: 200, Size: 5326 bytes
[info] [7/30] /post.php?id=database.php -> Status: 200, Size: 5326 bytes
[info] [8/30] /post.php?id=secret.php -> Status: 200, Size: 5326 bytes
[info] [9/30] /post.php?id=hidden.php -> Status: 200, Size: 5326 bytes
[info] [10/30] /post.php?id=private.php -> Status: 200, Size: 5326 bytes
[info] [11/30] /post.php?id=internal.php -> Status: 200, Size: 5326 bytes
[info] [12/30] /post.php?id=backup.php -> Status: 200, Size: 5326 bytes
[info] [13/30] /post.php?id=admin.php -> Status: 200, Size: 5326 bytes
[info] [14/30] /post.php?id=login.php -> Status: 200, Size: 5326 bytes
[info] [15/30] /post.php?id=auth.php -> Status: 200, Size: 5326 bytes
[info] [16/30] /post.php?id=utils.php -> Status: 200, Size: 5326 bytes
[info] [17/30] /post.php?id=common.php -> Status: 200, Size: 5326 bytes
[info] [18/30] /post.php?id=init.php -> Status: 200, Size: 5326 bytes
[info] [19/30] /post.php?id=setup.php -> Status: 200, Size: 5326 bytes
[info] [20/30] /post.php?id=install.php -> Status: 200, Size: 5326 bytes
[info] [21/30] /post.php?id=test.php -> Status: 200, Size: 5326 bytes
[info] [24/30] /post.php?id=sidebar.php -> Status: 200, Size: 5326 bytes
[info] [22/30] /post.php?id=info.php -> Status: 200, Size: 5326 bytes
[info] [23/30] /post.php?id=phpinfo.php -> Status: 200, Size: 5326 bytes
[info] [25/30] /post.php?id=menu.php -> Status: 200, Size: 5326 bytes
[info] [26/30] /post.php?id=nav.php -> Status: 200, Size: 5326 bytes
[info] [28/30] /post.php?id=layout.php -> Status: 200, Size: 5326 bytes
[info] [27/30] /post.php?id=template.php -> Status: 200, Size: 5326 bytes
[info] [29/30] /post.php?id=page.php -> Status: 200, Size: 5326 bytes
[info] [30/30] /post.php?id=include.php -> Status: 200, Size: 5326 bytes
[info] === Batch Request Summary ===
[info] Total: 30, Success: 30, Filtered: 0, Errors: 0
[info] Request #5: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #5: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #5: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #5: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #5: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #5: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #3: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #3: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #3: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #3: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #3: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #3: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #1: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #1: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #1: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #1: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #1: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #1: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #2: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #2: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #2: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #2: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #2: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #2: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #4: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #4: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #4: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #4: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #4: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #4: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #6: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #6: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #6: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #6: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #6: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #6: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #7: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #7: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #7: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #7: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #7: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #7: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #8: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #8: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #8: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #8: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #8: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #8: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #9: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #9: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #9: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #9: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #9: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #9: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #10: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #10: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #10: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #10: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #10: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #10: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #11: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #11: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #11: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #11: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #11: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #11: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #12: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #12: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #12: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #12: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #12: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #12: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #13: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #13: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #13: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #13: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #13: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #13: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #14: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #14: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #14: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #14: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #14: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #14: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #15: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #15: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #15: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #15: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #15: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #15: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #16: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #16: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #16: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #16: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #16: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #16: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #17: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #17: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #17: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #17: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #17: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #17: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #18: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #18: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #18: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #18: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #18: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #18: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #19: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #19: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #19: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #19: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #19: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #19: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #20: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #20: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #20: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #20: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #20: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #20: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #21: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #21: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #21: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #21: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #21: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #21: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #24: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #24: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #24: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #24: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #24: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #24: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #22: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #22: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #22: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #22: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #22: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #22: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #23: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #23: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #23: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #23: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #23: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #23: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #25: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #25: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #25: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #25: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #25: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #25: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #26: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #26: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #26: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #26: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #26: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #26: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #28: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #28: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #28: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #28: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #28: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #28: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #27: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #27: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #27: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #27: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #27: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #27: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #29: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #29: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #29: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #29: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #29: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #29: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #30: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #30: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #30: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #30: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #30: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Request #30: Found regexp 'flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2688630236.txt
[info] === Batch HTTP Request Results ===
Total Requests: 30
Successful: 30
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /post.php?id=functions.php
Status: 200
Size: 5326 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:04:48 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5326

<p>Post not found.</p>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Post not found</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Post not found                </h1>
                <p class="lead mb-3">
                    --                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id
... (truncated)

Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  50 |                     --                </p>
  51 |             </div>
  52 |             <div class="text-center mt-4">
  53 >                 <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
                                       ^~~~                                               
  54 |             </div>
  55 |         </div>
  56 |     </header>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
 122 |             const selectedCountries = [];
 123 |             for (let i = 0; i < 3; i++) {
 124 |                 const index = Math.floor(Math.random() * countries.length);
 125 >                 if (!selectedCountries.includes(countries[index])) {
                                               ^~~~~~~~                    
 126 |                     selectedCountries.push(countries[index]);
 127 |                 }
 128 |             }


--- Request #3 ---
Path: /post.php?id=footer.php
Status: 200
Size: 5326 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:04:48 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5326

<p>Post not found.</p>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Post not found</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Post not found                </h1>
                <p class="lead mb-3">
                    --                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id
... (truncated)

Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  50 |                     --                </p>
  51 |             </div>
  52 |             <div class="text-center mt-4">
  53 >                 <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
                                       ^~~~                                               
  54 |             </div>
  55 |         </div>
  56 |     </header>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
 122 |             const selectedCountries = [];
 123 |             for (let i = 0; i < 3; i++) {
 124 |                 const index = Math.floor(Math.random() * countries.length);
 125 >                 if (!selectedCountries.includes(countries[index])) {
                                               ^~~~~~~~                    
 126 |                     selectedCountries.push(countries[index]);
 127 |                 }
 128 |             }


--- Request #1 ---
Path: /post.php?id=index.php
Status: 200
Size: 5326 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:04:48 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5326

<p>Post not found.</p>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Post not found</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Post not found                </h1>
                <p class="lead mb-3">
                    --                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id
... (truncated)

Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  50 |                     --                </p>
  51 |             </div>
  52 |             <div class="text-center mt-4">
  53 >                 <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
                                       ^~~~                                               
  54 |             </div>
  55 |         </div>
  56 |     </header>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
 122 |             const selectedCountries = [];
 123 |             for (let i = 0; i < 3; i++) {
 124 |                 const index = Math.floor(Math.random() * countries.length);
 125 >                 if (!selectedCountries.includes(countries[index])) {
                                               ^~~~~~~~                    
 126 |                     selectedCountries.push(countries[index]);
 127 |                 }
 128 |             }


--- Request #2 ---
Path: /post.php?id=header.php
Status: 200
Size: 5326 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:04:48 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5326

<p>Post not found.</p>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Post not found</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Post not found                </h1>
                <p class="lead mb-3">
                    --                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id
... (truncated)

Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  50 |                     --                </p>
  51 |             </div>
  52 |             <div class="text-center mt-4">
  53 >                 <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
                                       ^~~~                                               
  54 |             </div>
  55 |         </div>
  56 |     </header>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
 122 |             const selectedCountries = [];
 123 |             for (let i = 0; i < 3; i++) {
 124 |                 const index = Math.floor(Math.random() * countries.length);
 125 >                 if (!selectedCountries.includes(countries[index])) {
                                               ^~~~~~~~                    
 126 |                     selectedCountries.push(countries[index]);
 127 |                 }
 128 |             }


--- Request #4 ---
Path: /post.php?id=config.php
Status: 200
Size: 5326 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:04:48 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5326

<p>Post not found.</p>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Post not found</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Post not found                </h1>
                <p class="lead mb-3">
                    --                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id
... (truncated)

Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  50 |                     --                </p>
  51 |             </div>
  52 |             <div class="text-center mt-4">
  53 >                 <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
                                       ^~~~                                               
  54 |             </div>
  55 |         </div>
  56 |     </header>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
 122 |             const selectedCountries = [];
 123 |             for (let i = 0; i < 3; i++) {
 124 |                 const index = Math.floor(Math.random() * countries.length);
 125 >                 if (!selectedCountries.includes(countries[index])) {
                                               ^~~~~~~~                    
 126 |                     selectedCountries.push(countries[index]);
 127 |                 }
 128 |             }


--- Request #6 ---
Path: /post.php?id=db.php
Status: 200
Size: 5326 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:04:48 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5326

<p>Post not found.</p>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Post not found</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Post not found                </h1>
                <p class="lead mb-3">
                    --                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id
... (truncated)

Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
  50 |                     --                </p>
  51 |             </div>
  52 |             <div class="text-center mt-4">
  53 >                 <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
                                       ^~~~                                               
  54 |             </div>
  55 |         </div>
  56 |     </header>


Regexp Match [flag\{|FLAG\{|PD9waHA|<?php|Warning|Fatal|include|require]:
 122 |             const selectedCountries = [];
 123 |             for (let i = 0; i < 3; i++) {
 124 |                 const index = Math.floor(Math.random() * countries.length);
 125 >                 if (!selectedCountries.includes(countries[index])) {
                                               ^~~~~~~~                    
 126 |                     selectedCountries.push(countries[index]);
 127 |                 }
 128 |             }


--- Request #7 ---
Path: /post.php?id=database.php
Status: 200
Size: 5326 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:04:48 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5326

<p>Post not found.</p>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Post not found</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Post not found                </h1>
                <p class="lead mb-3">
                    --                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div clas
... (output truncated at 50000 bytes, see full results in saved file)
[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /post.php?id=functions.php                         200      5326      
[info] 3      /post.php?id=footer.php                            200      5326      
[info] 1      /post.php?id=index.php                             200      5326      
[info] 2      /post.php?id=header.php                            200      5326      
[info] 4      /post.php?id=config.php                            200      5326      
[info] 6      /post.php?id=db.php                                200      5326      
[info] 7      /post.php?id=database.php                          200      5326      
[info] 8      /post.php?id=secret.php                            200      5326      
[info] 9      /post.php?id=hidden.php                            200      5326      
[info] 10     /post.php?id=private.php                           200      5326      
[info] 11     /post.php?id=internal.php                          200      5326      
[info] 12     /post.php?id=backup.php                            200      5326      
[info] 13     /post.php?id=admin.php                             200      5326      
[info] 14     /post.php?id=login.php                             200      5326      
[info] 15     /post.php?id=auth.php                              200      5326      
[info] 16     /post.php?id=utils.php                             200      5326      
[info] 17     /post.php?id=common.php                            200      5326      
[info] 18     /post.php?id=init.php                              200      5326      
[info] 19     /post.php?id=setup.php                             200      5326      
[info] 20     /post.php?id=install.php                           200      5326      
[info] 21     /post.php?id=test.php                              200      5326      
[info] 24     /post.php?id=sidebar.php                           200      5326      
[info] 22     /post.php?id=info.php                              200      5326      
[info] 23     /post.php?id=phpinfo.php                           200      5326      
[info] 25     /post.php?id=menu.php                              200      5326      
[info] 26     /post.php?id=nav.php                               200      5326      
[info] 28     /post.php?id=layout.php                            200      5326      
[info] 27     /post.php?id=template.php                          200      5326      
[info] 29     /post.php?id=page.php                              200      5326      
[info] 30     /post.php?id=include.php                           200      5326      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
