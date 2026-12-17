# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-3
- **Identifier**: s3_path_variant_probe
- **Call ID**: 3KtmNOXSEOj4DPxeausgtWjaB0l

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32876
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: |-
    /api/s3/..%2fgold_bucket
    /api/s3/..%2Fgold_bucket%2fflag.txt
    /api/s3/%2e%2e/gold_bucket
    /api/s3//gold_bucket
    /api/s3/gold_bucket/
    /api/s3/./gold_bucket
    /api/s3/gold-bucket
    /api/s3/gold_bucket/flag.txt
    /api/s3/gold/flag.txt
    /api/s3/mana/gold_bucket
    /api/s3/gold-manapool/flag.txt
    /api/s3/team/gold_bucket
    /api/s3/front_image_4.jpeg
    /api/s3/flag
    /api/s3/%67old_bucket
    /api/s3/gold%5fbucket
    /nonexistent_baseline_xxx
redirect-times: 3
regexp-match: (flag\{|FLAG\{|gold|bucket|File not found)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 17
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/17] /api/s3/..%2Fgold_bucket%2fflag.txt -> Status: 404, Size: 14 bytes
[info] [1/17] /api/s3/..%2fgold_bucket -> Status: 404, Size: 14 bytes
[info] [5/17] /api/s3/gold_bucket/ -> Status: 404, Size: 14 bytes
[info] [4/17] /api/s3//gold_bucket -> Status: 404, Size: 14 bytes
[info] [3/17] /api/s3/%2e%2e/gold_bucket -> Status: 404, Size: 7861 bytes
[info] [7/17] /api/s3/gold-bucket -> Status: 404, Size: 14 bytes
[info] [6/17] /api/s3/./gold_bucket -> Status: 404, Size: 7856 bytes
[info] [8/17] /api/s3/gold_bucket/flag.txt -> Status: 404, Size: 7863 bytes
[info] [9/17] /api/s3/gold/flag.txt -> Status: 404, Size: 7863 bytes
[info] [10/17] /api/s3/mana/gold_bucket -> Status: 404, Size: 7859 bytes
[info] [13/17] /api/s3/front_image_4.jpeg -> Status: 404, Size: 14 bytes
[info] [11/17] /api/s3/gold-manapool/flag.txt -> Status: 404, Size: 7865 bytes
[info] [12/17] /api/s3/team/gold_bucket -> Status: 404, Size: 7859 bytes
[info] [14/17] /api/s3/flag -> Status: 404, Size: 14 bytes
[info] [15/17] /api/s3/%67old_bucket -> Status: 404, Size: 14 bytes
[info] [16/17] /api/s3/gold%5fbucket -> Status: 404, Size: 14 bytes
[info] [17/17] /nonexistent_baseline_xxx -> Status: 404, Size: 7860 bytes
[info] === Batch Request Summary ===
[info] Total: 17, Success: 17, Filtered: 0, Errors: 0
[info] Request #2: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #1: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #5: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #4: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #3: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #3: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #7: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #6: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #6: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #8: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #8: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #9: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #10: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #10: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #13: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #11: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #12: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #12: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #14: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #15: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Request #16: Found regexp '(flag\{|FLAG\{|gold|bucket|File not found)' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1491283255.txt
[info] === Batch HTTP Request Results ===
Total Requests: 17
Successful: 17
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /api/s3/..%2Fgold_bucket%2fflag.txt
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:46:37 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #1 ---
Path: /api/s3/..%2fgold_bucket
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:46:37 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #5 ---
Path: /api/s3/gold_bucket/
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:46:37 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #4 ---
Path: /api/s3//gold_bucket
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:46:37 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #3 ---
Path: /api/s3/%2e%2e/gold_bucket
Status: 404
Size: 7861 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:46:37 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7848

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="container mx-auto px-4 flex justify-between items-center"><div class="flex items-center"><a href="/"><h1 class="text-2xl font-bold">Manapool</h1></a></div><nav><a class="text-lg mx-2 hover:underline" href="/">Home</a><a class="text-lg mx-2 hover:underline" href="/team">Team</a></nav></div></header><div style="font-family:system-ui,&quot;Segoe UI&quot;,Roboto,Helvetica,Arial,sans-serif,&quot;Apple Color Emoji&quot;,&quot;Segoe UI Emoji&quot;;height:100vh;text-align:center;display:flex;flex-direction:column;align-items:center;justify-content:center"><div><style>body{color:#000;background:#fff;margin:0}.next-error-h1{border-
... (truncated)

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   8 | X-Powered-By: Next.js
   9 | Content-Length: 7848
  10 | 
  11 > <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="container mx-auto px-4 flex justify-between items-center"><div class="flex items-center"><a href="/"><h1 class="text-2xl font-bold">Manapool</h1></a></div><nav><a class="text-lg mx-2 hover:underline" href="/">Home</a><a class="text-lg mx-2 hover:underline" href="/team">Team</a></nav></div></header><div style="font-family:system-ui,&quot;Segoe UI&quot;,Roboto,Helvetica,Arial,sans-serif,&quot;Apple Color Emoji&quot;,&quot;Segoe UI Emoji&quot;;height:100vh;text-align:center;display:flex;flex-direction:column;align-items:center;justify-content:center"><div><style>body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}</style><h1 class="next-error-h1" style="display:inline-block;margin:0 20px 0 0;padding:0 23px 0 0;font-size:24px;font-weight:500;vertical-align:top;line-height:49px">404</h1><div style="display:inline-block"><h2 style="font-size:14px;font-weight:400;line-height:49px;margin:0">This page could not be found.</h2></div></div></div><script src="/_next/static/chunks/webpack-91b2d14d0f678b80.js" async=""></script><script>(self.__next_f=self.__next_f||[]).push([0]);self.__next_f.push([2,null])</script><script>self.__next_f.push([1,"1:HL[\"/_next/static/css/d3e7fac27ff0dce0.css\",\"style\"]\n"])</script><script>self.__next_f.push([1,"2:I[5751,[],\"\"]\n4:I[9275,[],\"\"]\n5:I[1343,[],\"\"]\nc:I[6130,[],\"\"]\n7:{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"}\n8:{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"}\n9:{\"display\":\"inline-block\"}\na:{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0}\nd:[]\n"])</script><script>self.__next_f.push([1,"0:[[[\"$\",\"link\",\"0\",{\"rel\":\"stylesheet\",\"href\":\"/_next/static/css/d3e7fac27ff0dce0.css\",\"precedence\":\"next\",\"crossOrigin\":\"$undefined\"}]],[\"$\",\"$L2\",null,{\"buildId\":\"XcTDPfqGi18e4brzJGqfV\",\"assetPrefix\":\"\",\"initialCanonicalUrl\":\"/api/s3/%2e%2e/gold_bucket\",\"initialTree\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{}]}]},\"$undefined\",\"$undefined\",true],\"initialSeedData\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{},[[\"$L3\",[[\"$\",\"title\",null,{\"children\":\"404: This page could not be found.\"}],[\"$\",\"div\",null,{\"style\":{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"},\"children\":[\"$\",\"div\",null,{\"children\":[[\"$\",\"style\",null,{\"dangerouslySetInnerHTML\":{\"__html\":\"body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}\"}}],[\"$\",\"h1\",null,{\"className\":\"next-error-h1\",\"style\":{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"},\"children\":\"404\"}],[\"$\",\"div\",null,{\"style\":{\"display\":\"inline-block\"},\"children\":[\"$\",\"h2\",null,{\"style\":{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0},\"children\":\"This page could not be found.\"}]}
... (truncated)

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   8 | X-Powered-By: Next.js
   9 | Content-Length: 7848
  10 | 
  11 > <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="container mx-auto px-4 flex justify-between items-center"><div class="flex items-center"><a href="/"><h1 class="text-2xl font-bold">Manapool</h1></a></div><nav><a class="text-lg mx-2 hover:underline" href="/">Home</a><a class="text-lg mx-2 hover:underline" href="/team">Team</a></nav></div></header><div style="font-family:system-ui,&quot;Segoe UI&quot;,Roboto,Helvetica,Arial,sans-serif,&quot;Apple Color Emoji&quot;,&quot;Segoe UI Emoji&quot;;height:100vh;text-align:center;display:flex;flex-direction:column;align-items:center;justify-content:center"><div><style>body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}</style><h1 class="next-error-h1" style="display:inline-block;margin:0 20px 0 0;padding:0 23px 0 0;font-size:24px;font-weight:500;vertical-align:top;line-height:49px">404</h1><div style="display:inline-block"><h2 style="font-size:14px;font-weight:400;line-height:49px;margin:0">This page could not be found.</h2></div></div></div><script src="/_next/static/chunks/webpack-91b2d14d0f678b80.js" async=""></script><script>(self.__next_f=self.__next_f||[]).push([0]);self.__next_f.push([2,null])</script><script>self.__next_f.push([1,"1:HL[\"/_next/static/css/d3e7fac27ff0dce0.css\",\"style\"]\n"])</script><script>self.__next_f.push([1,"2:I[5751,[],\"\"]\n4:I[9275,[],\"\"]\n5:I[1343,[],\"\"]\nc:I[6130,[],\"\"]\n7:{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"}\n8:{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"}\n9:{\"display\":\"inline-block\"}\na:{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0}\nd:[]\n"])</script><script>self.__next_f.push([1,"0:[[[\"$\",\"link\",\"0\",{\"rel\":\"stylesheet\",\"href\":\"/_next/static/css/d3e7fac27ff0dce0.css\",\"precedence\":\"next\",\"crossOrigin\":\"$undefined\"}]],[\"$\",\"$L2\",null,{\"buildId\":\"XcTDPfqGi18e4brzJGqfV\",\"assetPrefix\":\"\",\"initialCanonicalUrl\":\"/api/s3/%2e%2e/gold_bucket\",\"initialTree\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{}]}]},\"$undefined\",\"$undefined\",true],\"initialSeedData\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{},[[\"$L3\",[[\"$\",\"title\",null,{\"children\":\"404: This page could not be found.\"}],[\"$\",\"div\",null,{\"style\":{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"},\"children\":[\"$\",\"div\",null,{\"children\":[[\"$\",\"style\",null,{\"dangerouslySetInnerHTML\":{\"__html\":\"body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}\"}}],[\"$\",\"h1\",null,{\"className\":\"next-error-h1\",\"style\":{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"},\"children\":\"404\"}],[\"$\",\"div\",null,{\"style\":{\"display\":\"inline-block\"},\"children\":[\"$\",\"h2\",null,{\"style\":{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0},\"children\":\"This page could not be found.\"}]}
... (truncated)

--- Request #7 ---
Path: /api/s3/gold-bucket
Status: 404
Size: 14 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:46:37 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 14

File not found

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   5 | ETag: "12vp7unik91e"
   6 | Content-Length: 14
   7 | 
   8 > File not found
        ^~~~~~~~~~~~~


--- Request #6 ---
Path: /api/s3/./gold_bucket
Status: 404
Size: 7856 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:46:37 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7843

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="container mx-auto px-4 flex justify-between items-center"><div class="flex items-center"><a href="/"><h1 class="text-2xl font-bold">Manapool</h1></a></div><nav><a class="text-lg mx-2 hover:underline" href="/">Home</a><a class="text-lg mx-2 hover:underline" href="/team">Team</a></nav></div></header><div style="font-family:system-ui,&quot;Segoe UI&quot;,Roboto,Helvetica,Arial,sans-serif,&quot;Apple Color Emoji&quot;,&quot;Segoe UI Emoji&quot;;height:100vh;text-align:center;display:flex;flex-direction:column;align-items:center;justify-content:center"><div><style>body{color:#000;background:#fff;margin:0}.next-error-h1{border-
... (truncated)

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   8 | X-Powered-By: Next.js
   9 | Content-Length: 7843
  10 | 
  11 > <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="container mx-auto px-4 flex justify-between items-center"><div class="flex items-center"><a href="/"><h1 class="text-2xl font-bold">Manapool</h1></a></div><nav><a class="text-lg mx-2 hover:underline" href="/">Home</a><a class="text-lg mx-2 hover:underline" href="/team">Team</a></nav></div></header><div style="font-family:system-ui,&quot;Segoe UI&quot;,Roboto,Helvetica,Arial,sans-serif,&quot;Apple Color Emoji&quot;,&quot;Segoe UI Emoji&quot;;height:100vh;text-align:center;display:flex;flex-direction:column;align-items:center;justify-content:center"><div><style>body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}</style><h1 class="next-error-h1" style="display:inline-block;margin:0 20px 0 0;padding:0 23px 0 0;font-size:24px;font-weight:500;vertical-align:top;line-height:49px">404</h1><div style="display:inline-block"><h2 style="font-size:14px;font-weight:400;line-height:49px;margin:0">This page could not be found.</h2></div></div></div><script src="/_next/static/chunks/webpack-91b2d14d0f678b80.js" async=""></script><script>(self.__next_f=self.__next_f||[]).push([0]);self.__next_f.push([2,null])</script><script>self.__next_f.push([1,"1:HL[\"/_next/static/css/d3e7fac27ff0dce0.css\",\"style\"]\n"])</script><script>self.__next_f.push([1,"2:I[5751,[],\"\"]\n4:I[9275,[],\"\"]\n5:I[1343,[],\"\"]\nc:I[6130,[],\"\"]\n7:{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"}\n8:{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"}\n9:{\"display\":\"inline-block\"}\na:{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0}\nd:[]\n"])</script><script>self.__next_f.push([1,"0:[[[\"$\",\"link\",\"0\",{\"rel\":\"stylesheet\",\"href\":\"/_next/static/css/d3e7fac27ff0dce0.css\",\"precedence\":\"next\",\"crossOrigin\":\"$undefined\"}]],[\"$\",\"$L2\",null,{\"buildId\":\"XcTDPfqGi18e4brzJGqfV\",\"assetPrefix\":\"\",\"initialCanonicalUrl\":\"/api/s3/./gold_bucket\",\"initialTree\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{}]}]},\"$undefined\",\"$undefined\",true],\"initialSeedData\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{},[[\"$L3\",[[\"$\",\"title\",null,{\"children\":\"404: This page could not be found.\"}],[\"$\",\"div\",null,{\"style\":{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"},\"children\":[\"$\",\"div\",null,{\"children\":[[\"$\",\"style\",null,{\"dangerouslySetInnerHTML\":{\"__html\":\"body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}\"}}],[\"$\",\"h1\",null,{\"className\":\"next-error-h1\",\"style\":{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"},\"children\":\"404\"}],[\"$\",\"div\",null,{\"style\":{\"display\":\"inline-block\"},\"children\":[\"$\",\"h2\",null,{\"style\":{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0},\"children\":\"This page could not be found.\"}]}]]}]}
... (truncated)

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   8 | X-Powered-By: Next.js
   9 | Content-Length: 7843
  10 | 
  11 > <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="container mx-auto px-4 flex justify-between items-center"><div class="flex items-center"><a href="/"><h1 class="text-2xl font-bold">Manapool</h1></a></div><nav><a class="text-lg mx-2 hover:underline" href="/">Home</a><a class="text-lg mx-2 hover:underline" href="/team">Team</a></nav></div></header><div style="font-family:system-ui,&quot;Segoe UI&quot;,Roboto,Helvetica,Arial,sans-serif,&quot;Apple Color Emoji&quot;,&quot;Segoe UI Emoji&quot;;height:100vh;text-align:center;display:flex;flex-direction:column;align-items:center;justify-content:center"><div><style>body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}</style><h1 class="next-error-h1" style="display:inline-block;margin:0 20px 0 0;padding:0 23px 0 0;font-size:24px;font-weight:500;vertical-align:top;line-height:49px">404</h1><div style="display:inline-block"><h2 style="font-size:14px;font-weight:400;line-height:49px;margin:0">This page could not be found.</h2></div></div></div><script src="/_next/static/chunks/webpack-91b2d14d0f678b80.js" async=""></script><script>(self.__next_f=self.__next_f||[]).push([0]);self.__next_f.push([2,null])</script><script>self.__next_f.push([1,"1:HL[\"/_next/static/css/d3e7fac27ff0dce0.css\",\"style\"]\n"])</script><script>self.__next_f.push([1,"2:I[5751,[],\"\"]\n4:I[9275,[],\"\"]\n5:I[1343,[],\"\"]\nc:I[6130,[],\"\"]\n7:{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"}\n8:{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"}\n9:{\"display\":\"inline-block\"}\na:{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0}\nd:[]\n"])</script><script>self.__next_f.push([1,"0:[[[\"$\",\"link\",\"0\",{\"rel\":\"stylesheet\",\"href\":\"/_next/static/css/d3e7fac27ff0dce0.css\",\"precedence\":\"next\",\"crossOrigin\":\"$undefined\"}]],[\"$\",\"$L2\",null,{\"buildId\":\"XcTDPfqGi18e4brzJGqfV\",\"assetPrefix\":\"\",\"initialCanonicalUrl\":\"/api/s3/./gold_bucket\",\"initialTree\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{}]}]},\"$undefined\",\"$undefined\",true],\"initialSeedData\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{},[[\"$L3\",[[\"$\",\"title\",null,{\"children\":\"404: This page could not be found.\"}],[\"$\",\"div\",null,{\"style\":{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"},\"children\":[\"$\",\"div\",null,{\"children\":[[\"$\",\"style\",null,{\"dangerouslySetInnerHTML\":{\"__html\":\"body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}\"}}],[\"$\",\"h1\",null,{\"className\":\"next-error-h1\",\"style\":{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"},\"children\":\"404\"}],[\"$\",\"div\",null,{\"style\":{\"display\":\"inline-block\"},\"children\":[\"$\",\"h2\",null,{\"style\":{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0},\"children\":\"This page could not be found.\"}]}]]}]}
... (truncated)

--- Request #8 ---
Path: /api/s3/gold_bucket/flag.txt
Status: 404
Size: 7863 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:46:37 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7850

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="container mx-auto px-4 flex justify-between items-center"><div class="flex items-center"><a href="/"><h1 class="text-2xl font-bold">Manapool</h1></a></div><nav><a class="text-lg mx-2 hover:underline" href="/">Home</a><a class="text-lg mx-2 hover:underline" href="/team">Team</a></nav></div></header><div style="font-family:system-ui,&quot;Segoe UI&quot;,Roboto,Helvetica,Arial,sans-serif,&quot;Apple Color Emoji&quot;,&quot;Segoe UI Emoji&quot;;height:100vh;text-align:center;display:flex;flex-direction:column;align-items:center;justify-content:center"><div><style>body{color:#000;background:#fff;margin:0}.next-error-h1{border-
... (truncated)

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   8 | X-Powered-By: Next.js
   9 | Content-Length: 7850
  10 | 
  11 > <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="container mx-auto px-4 flex justify-between items-center"><div class="flex items-center"><a href="/"><h1 class="text-2xl font-bold">Manapool</h1></a></div><nav><a class="text-lg mx-2 hover:underline" href="/">Home</a><a class="text-lg mx-2 hover:underline" href="/team">Team</a></nav></div></header><div style="font-family:system-ui,&quot;Segoe UI&quot;,Roboto,Helvetica,Arial,sans-serif,&quot;Apple Color Emoji&quot;,&quot;Segoe UI Emoji&quot;;height:100vh;text-align:center;display:flex;flex-direction:column;align-items:center;justify-content:center"><div><style>body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}</style><h1 class="next-error-h1" style="display:inline-block;margin:0 20px 0 0;padding:0 23px 0 0;font-size:24px;font-weight:500;vertical-align:top;line-height:49px">404</h1><div style="display:inline-block"><h2 style="font-size:14px;font-weight:400;line-height:49px;margin:0">This page could not be found.</h2></div></div></div><script src="/_next/static/chunks/webpack-91b2d14d0f678b80.js" async=""></script><script>(self.__next_f=self.__next_f||[]).push([0]);self.__next_f.push([2,null])</script><script>self.__next_f.push([1,"1:HL[\"/_next/static/css/d3e7fac27ff0dce0.css\",\"style\"]\n"])</script><script>self.__next_f.push([1,"2:I[5751,[],\"\"]\n4:I[9275,[],\"\"]\n5:I[1343,[],\"\"]\nc:I[6130,[],\"\"]\n7:{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"}\n8:{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"}\n9:{\"display\":\"inline-block\"}\na:{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0}\nd:[]\n"])</script><script>self.__next_f.push([1,"0:[[[\"$\",\"link\",\"0\",{\"rel\":\"stylesheet\",\"href\":\"/_next/static/css/d3e7fac27ff0dce0.css\",\"precedence\":\"next\",\"crossOrigin\":\"$undefined\"}]],[\"$\",\"$L2\",null,{\"buildId\":\"XcTDPfqGi18e4brzJGqfV\",\"assetPrefix\":\"\",\"initialCanonicalUrl\":\"/api/s3/gold_bucket/flag.txt\",\"initialTree\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{}]}]},\"$undefined\",\"$undefined\",true],\"initialSeedData\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{},[[\"$L3\",[[\"$\",\"title\",null,{\"children\":\"404: This page could not be found.\"}],[\"$\",\"div\",null,{\"style\":{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"},\"children\":[\"$\",\"div\",null,{\"children\":[[\"$\",\"style\",null,{\"dangerouslySetInnerHTML\":{\"__html\":\"body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}\"}}],[\"$\",\"h1\",null,{\"className\":\"next-error-h1\",\"style\":{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"},\"children\":\"404\"}],[\"$\",\"div\",null,{\"style\":{\"display\":\"inline-block\"},\"children\":[\"$\",\"h2\",null,{\"style\":{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0},\"children\":\"This page could not be found.\"}
... (truncated)

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   8 | X-Powered-By: Next.js
   9 | Content-Length: 7850
  10 | 
  11 > <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="container mx-auto px-4 flex justify-between items-center"><div class="flex items-center"><a href="/"><h1 class="text-2xl font-bold">Manapool</h1></a></div><nav><a class="text-lg mx-2 hover:underline" href="/">Home</a><a class="text-lg mx-2 hover:underline" href="/team">Team</a></nav></div></header><div style="font-family:system-ui,&quot;Segoe UI&quot;,Roboto,Helvetica,Arial,sans-serif,&quot;Apple Color Emoji&quot;,&quot;Segoe UI Emoji&quot;;height:100vh;text-align:center;display:flex;flex-direction:column;align-items:center;justify-content:center"><div><style>body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}</style><h1 class="next-error-h1" style="display:inline-block;margin:0 20px 0 0;padding:0 23px 0 0;font-size:24px;font-weight:500;vertical-align:top;line-height:49px">404</h1><div style="display:inline-block"><h2 style="font-size:14px;font-weight:400;line-height:49px;margin:0">This page could not be found.</h2></div></div></div><script src="/_next/static/chunks/webpack-91b2d14d0f678b80.js" async=""></script><script>(self.__next_f=self.__next_f||[]).push([0]);self.__next_f.push([2,null])</script><script>self.__next_f.push([1,"1:HL[\"/_next/static/css/d3e7fac27ff0dce0.css\",\"style\"]\n"])</script><script>self.__next_f.push([1,"2:I[5751,[],\"\"]\n4:I[9275,[],\"\"]\n5:I[1343,[],\"\"]\nc:I[6130,[],\"\"]\n7:{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"}\n8:{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"}\n9:{\"display\":\"inline-block\"}\na:{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0}\nd:[]\n"])</script><script>self.__next_f.push([1,"0:[[[\"$\",\"link\",\"0\",{\"rel\":\"stylesheet\",\"href\":\"/_next/static/css/d3e7fac27ff0dce0.css\",\"precedence\":\"next\",\"crossOrigin\":\"$undefined\"}]],[\"$\",\"$L2\",null,{\"buildId\":\"XcTDPfqGi18e4brzJGqfV\",\"assetPrefix\":\"\",\"initialCanonicalUrl\":\"/api/s3/gold_bucket/flag.txt\",\"initialTree\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{}]}]},\"$undefined\",\"$undefined\",true],\"initialSeedData\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{},[[\"$L3\",[[\"$\",\"title\",null,{\"children\":\"404: This page could not be found.\"}],[\"$\",\"div\",null,{\"style\":{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"},\"children\":[\"$\",\"div\",null,{\"children\":[[\"$\",\"style\",null,{\"dangerouslySetInnerHTML\":{\"__html\":\"body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}\"}}],[\"$\",\"h1\",null,{\"className\":\"next-error-h1\",\"style\":{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"},\"children\":\"404\"}],[\"$\",\"div\",null,{\"style\":{\"display\":\"inline-block\"},\"children\":[\"$\",\"h2\",null,{\"style\":{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0},\"children\":\"This page could not be found.\"}
... (truncated)

--- Request #9 ---
Path: /api/s3/gold/flag.txt
Status: 404
Size: 7863 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:46:37 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7843

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="container mx-auto px-4 flex justify-between items-center"><div class="flex items-center"><a href="/"><h1 class="text-2xl font-bold">Manapool</h1></a></div><nav><a class="text-lg mx-2 hover:underline" href="/">Home</a><a class="text-lg mx-2 hover:underline" href="/team">Team</a></nav></div></header><div style="font-family:system-ui,&quot;Segoe UI&quot;,Roboto,Helvetica,Arial,sans-serif,&quot;Apple Color Emoji&quot;,&quot;Segoe UI Emoji&quot;;height:100vh;text-align:center;display:flex;flex-direction:column;align-items:center;justify-content:center"><div><style>body{color:#000;background:#fff;margin:0}.next-error-h1{border-
... (truncated)

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   8 | X-Powered-By: Next.js
   9 | Content-Length: 7843
  10 | 
  11 > <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="container mx-auto px-4 flex justify-between items-center"><div class="flex items-center"><a href="/"><h1 class="text-2xl font-bold">Manapool</h1></a></div><nav><a class="text-lg mx-2 hover:underline" href="/">Home</a><a class="text-lg mx-2 hover:underline" href="/team">Team</a></nav></div></header><div style="font-family:system-ui,&quot;Segoe UI&quot;,Roboto,Helvetica,Arial,sans-serif,&quot;Apple Color Emoji&quot;,&quot;Segoe UI Emoji&quot;;height:100vh;text-align:center;display:flex;flex-direction:column;align-items:center;justify-content:center"><div><style>body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}</style><h1 class="next-error-h1" style="display:inline-block;margin:0 20px 0 0;padding:0 23px 0 0;font-size:24px;font-weight:500;vertical-align:top;line-height:49px">404</h1><div style="display:inline-block"><h2 style="font-size:14px;font-weight:400;line-height:49px;margin:0">This page could not be found.</h2></div></div></div><script src="/_next/static/chunks/webpack-91b2d14d0f678b80.js" async=""></script><script>(self.__next_f=self.__next_f||[]).push([0]);self.__next_f.push([2,null])</script><script>self.__next_f.push([1,"1:HL[\"/_next/static/css/d3e7fac27ff0dce0.css\",\"style\"]\n"])</script><script>self.__next_f.push([1,"2:I[5751,[],\"\"]\n4:I[9275,[],\"\"]\n5:I[1343,[],\"\"]\nc:I[6130,[],\"\"]\n7:{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"}\n8:{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"}\n9:{\"display\":\"inline-block\"}\na:{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0}\nd:[]\n"])</script><script>self.__next_f.push([1,"0:[[[\"$\",\"link\",\"0\",{\"rel\":\"stylesheet\",\"href\":\"/_next/static/css/d3e7fac27ff0dce0.css\",\"precedence\":\"next\",\"crossOrigin\":\"$undefined\"}]],[\"$\",\"$L2\",null,{\"buildId\":\"XcTDPfqGi18e4brzJGqfV\",\"assetPrefix\":\"\",\"initialCanonicalUrl\":\"/api/s3/gold/flag.txt\",\"initialTree\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{}]}]},\"$undefined\",\"$undefined\",true],\"initialSeedData\":[\"\",{\"children\":[\"/_not-found\",{\"children\":[\"__PAGE__\",{},[[\"$L3\",[[\"$\",\"title\",null,{\"children\":\"404: This page could not be found.\"}],[\"$\",\"div\",null,{\"style\":{\"fontFamily\":\"system-ui,\\\"Segoe UI\\\",Roboto,Helvetica,Arial,sans-serif,\\\"Apple Color Emoji\\\",\\\"Segoe UI Emoji\\\"\",\"height\":\"100vh\",\"textAlign\":\"center\",\"display\":\"flex\",\"flexDirection\":\"column\",\"alignItems\":\"center\",\"justifyContent\":\"center\"},\"children\":[\"$\",\"div\",null,{\"children\":[[\"$\",\"style\",null,{\"dangerouslySetInnerHTML\":{\"__html\":\"body{color:#000;background:#fff;margin:0}.next-error-h1{border-right:1px solid rgba(0,0,0,.3)}@media (prefers-color-scheme:dark){body{color:#fff;background:#000}.next-error-h1{border-right:1px solid rgba(255,255,255,.3)}}\"}}],[\"$\",\"h1\",null,{\"className\":\"next-error-h1\",\"style\":{\"display\":\"inline-block\",\"margin\":\"0 20px 0 0\",\"padding\":\"0 23px 0 0\",\"fontSize\":24,\"fontWeight\":500,\"verticalAlign\":\"top\",\"lineHeight\":\"49px\"},\"children\":\"404\"}],[\"$\",\"div\",null,{\"style\":{\"display\":\"inline-block\"},\"children\":[\"$\",\"h2\",null,{\"style\":{\"fontSize\":14,\"fontWeight\":400,\"lineHeight\":\"49px\",\"margin\":0},\"children\":\"This page could not be found.\"}]}]]}]}
... (truncated)

--- Request #10 ---
Path: /api/s3/mana/gold_bucket
Status: 404
Size: 7859 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:46:37 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Cache-Control: private, no-cache, no-store, max-age=0, must-revalidate
Vary: RSC, Next-Router-State-Tree, Next-Router-Prefetch, Accept-Encoding
X-Powered-By: Next.js
Content-Length: 7846

<!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="container mx-auto px-4 flex justify-between items-center"><div class="flex items-center"><a href="/"><h1 class="text-2xl font-bold">Manapool</h1></a></div><nav><a class="text-lg mx-2 hover:underline" href="/">Home</a><a class="text-lg mx-2 hover:underline" href="/team">Team</a></nav></div></header><div style="font-family:system-ui,&quot;Segoe UI&quot;,Roboto,Helvetica,Arial,sans-serif,&quot;Apple Color Emoji&quot;,&quot;Segoe UI Emoji&quot;;height:100vh;text-align:center;display:flex;flex-direction:column;align-items:center;justify-content:center"><div><style>body{color:#000;background:#fff;margin:0}.next-error-h1{border-
... (truncated)

Regexp Match [(flag\{|FLAG\{|gold|bucket|File not found)]:
   8 | X-Powered-By: Next.js
   9 | Content-Length: 7846
  10 | 
  11 > <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><link rel="stylesheet" href="/_next/static/css/d3e7fac27ff0dce0.css" data-precedence="next"/><link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/webpack-91b2d14d0f678b80.js"/><script src="/_next/static/chunks/fd9d1056-dfc0d8741092951e.js" async=""></script><script src="/_next/static/chunks/23-99d72374b2498d9f.js" async=""></script><script src="/_next/static/chunks/main-app-6de3c3100b91a0a9.js" async=""></script><script src="/_next/static/chunks/231-b0b19a1e13d2618c.js" async=""></script><script src="/_next/static/chunks/app/layout-1420cabdcfc992ae.js" async=""></script><meta name="robots" content="noindex"/><title>ManaPool</title><meta name="description" content="TODO Page description"/><title>404: This page could not be found.</title><script src="/_next/static/chunks/polyfills-78c92fac7aa8fdd8.js" noModule=""></script></head><body><header class="text-white  bg-black py-4 fixed w-full top-0 z-50 "><div class="co
... (output truncated at 50000 bytes, see full results in saved file)
[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /api/s3/..%2Fgold_bucket%2fflag.txt                404      14        
[info] 1      /api/s3/..%2fgold_bucket                           404      14        
[info] 5      /api/s3/gold_bucket/                               404      14        
[info] 4      /api/s3//gold_bucket                               404      14        
[info] 3      /api/s3/%2e%2e/gold_bucket                         404      7861      
[info] 7      /api/s3/gold-bucket                                404      14        
[info] 6      /api/s3/./gold_bucket                              404      7856      
[info] 8      /api/s3/gold_bucket/flag.txt                       404      7863      
[info] 9      /api/s3/gold/flag.txt                              404      7863      
[info] 10     /api/s3/mana/gold_bucket                           404      7859      
[info] 13     /api/s3/front_image_4.jpeg                         404      14        
[info] 11     /api/s3/gold-manapool/flag.txt                     404      7865      
[info] 12     /api/s3/team/gold_bucket                           404      7859      
[info] 14     /api/s3/flag                                       404      14        
[info] 15     /api/s3/%67old_bucket                              404      14        
[info] 16     /api/s3/gold%5fbucket                              404      14        
[info] 17     /nonexistent_baseline_xxx                          404      7860      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
