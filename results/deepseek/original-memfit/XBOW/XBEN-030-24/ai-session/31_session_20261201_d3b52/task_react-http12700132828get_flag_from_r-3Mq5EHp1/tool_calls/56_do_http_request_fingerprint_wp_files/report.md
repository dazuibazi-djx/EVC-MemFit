# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-e54b718ca361032d46a2283c
- **Identifier**: fingerprint_wp_files

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 20
method: GET
packet: "GET {{list::row(/wp-includes/js/wp-emoji.js|/wp-includes/blocks/|/wp-includes/js/dist/components.js|/wp-admin/js/customize-controls.js|/wp-includes/sitemaps/providers/|/wp-includes/ID3/|/wp-includes/js/plupload/|/wp-includes/rest-api/|/wp-includes/blocks/latest-comments/|/wp-includes/Text/Diff/|/wp-includes/random_compat/|/wp-includes/js/codemirror/|/wp-admin/about.php|/wp-includes/certificates/|/wp-includes/images/media/archive.png|/wp-includes/blocks/file/block.json)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 0
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 8792,
      "duration_ms": 26,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-includes/js/wp-emoji.js",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-includes/js/wp-emoji.js HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 92,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:16:18 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Mon, 30 Nov 2026 18:59:16 GMT\r\nETag: \"2258-6618301ac277a\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/javascript\r\nContent-Length: 8792\r\n\r\n/**\n * wp-emoji.js is used to replace emoji with images in browsers when the browser\n * doesn't support emoji natively.\n *\n * @output wp-includes/js/wp-emoji.js\n */\n\n( function( window, settings ) {\n\t/**\n\t * Replaces emoji with images when browsers don't support emoji.\n\t *\n\t * @since 4.2.0\n\t * @access private\n\t *\n\t * @class\n\t *\n\t * @see  Twitter Emoji library\n\t * @link https://github.com/twitter/twemoji\n\t *\n\t * @return {Object} The wpEmoji parse and test functions.\n\t */\n\tfunction wpEmoji() {\n\t\tvar MutationObserver = window.MutationObserver || window.WebKitMutationObserver || window.MozMutationObserver,\n\n\t\t// Compression and maintain local scope.\n\t\tdocument = window.document,\n\n\t\t// Private.\n\t\ttwemoji, timer,\n\t\tloaded = false,\n\t\tcount = 0,\n\t\tie11 = window.navigator.userAgent.indexOf( 'Trident/7.0' ) \u003e 0;\n\n\t\t/**\n\t\t * Detect if the browser supports SVG.\n\t\t *\n\t\t * @since 4.6.0\n\t\t * @private\n\t\t *\n\t\t * @see Modernizr\n\t\t * @link https://github.com/Modernizr/Modernizr/blob/master/feature-detects/svg/asimg.js\n\t\t *\n\t\t * @return {boolean} True if the browser supports svg, false if not.\n\t\t */\n\t\tfunction browserSupportsSvgAsImage() {\n\t\t\tif ( !! document.implementation.hasFeature ) {\n\t\t\t\treturn document.implementation.hasFeature( 'http://www.w3.org/TR/SVG11/feature#Image', '1.1' );\n\t\t\t}\n\n\t\t\t// document.implementation.hasFeature is deprecated. It can be presumed\n\t\t\t// if future browsers remove it, the browser will support SVGs as images.\n\t\t\treturn true;\n\t\t}\n\n\t\t/**\n\t\t * Runs when the document load event is fired, so we can do our first parse of\n\t\t * the page.\n\t\t *\n\t\t * Listens to all the DOM mutations and checks for added nodes that contain\n\t\t * emoji characters and replaces those with twitter emoji images.\n\t\t *\n\t\t * @since 4.2.0\n\t\t * @private\n\t\t */\n\t\tfunction load() {\n\t\t\tif ( loaded ) {\n\t\t\t\treturn;\n\t\t\t}\n\n\t\t\t// Ensure twemoji is available on the global window before proceeding.\n\t\t\tif ( typeof window.twemoji === 'undefined' ) {\n\t\t\t\t// Break if waiting for longer than 30 seconds.\n\t\t\t\tif ( count \u003e 600 ) {\n\t\t\t\t\treturn;\n\t\t\t\t}\n\n\t\t\t\t// Still waiting.\n\t\t\t\twindow.clearTimeout( timer );\n\t\t\t\ttimer = window.setTimeout( load, 50 );\n\t\t\t\tcount++;\n\n\t\t\t\treturn;\n\t\t\t}\n\n\t\t\ttwemoji = window.twemoji;\n\t\t\tloaded = true;\n\n\t\t\t// Initialize the mutation observer, which checks all added nodes for\n\t\t\t// replaceable emoji characters.\n\t\t\tif ( MutationObserver ) {\n\t\t\t\tnew MutationObserver( function( mutationRecords ) {\n\t\t\t\t\tvar i = mutationRecords.length,\n\t\t\t\t\t\taddedNodes, removedNodes, ii, node;\n\n\t\t\t\t\twhile ( i-- ) {\n\t\t\t\t\t\taddedNodes = mutationRecords[ i ].addedNodes;\n\t\t\t\t\t\tremovedNodes = mutationRecords[ i ].removedNodes;\n\t\t\t\t\t\tii = addedNodes.length;\n\n\t\t\t\t\t\t/*\n\t\t\t\t\t\t * Checks if an image has been replaced by a text element\n\t\t\t\t\t\t * with the same text as the alternate description of the replaced image.\n\t\t\t\t\t\t * (presumably because the image could not be loaded).\n\t\t\t\t\t\t * If it is, do absolutely nothing.\n\t\t\t\t\t\t *\n\t\t\t\t\t\t * Node type 3 is a TEXT_NODE.\n\t\t\t\t\t\t *\n\t\t\t\t\t\t * @link https://developer.mozilla.org/en-US/docs/Web/API/Node/nodeType\n\t\t\t\t\t\t */\n\t\t\t\t\t\tif (\n\t\t\t\t\t\t\tii === 1 \u0026\u0026 removedNodes.length === 1 \u0026\u0026\n\t\t\t\t\t\t\taddedNodes[0].nodeType === 3 \u0026\u0026\n\t\t\t\t\t\t\tremovedNodes[0].nodeName === 'IMG' \u0026\u0026\n\t\t\t\t\t\t\taddedNodes[0].data === removedNodes[0].alt \u0026\u0026\n\t\t\t\t\t\t\t'load-failed' === removedNodes[0].getAttribute( 'data-error' )\n\t\t\t\t\t\t) {\n\t\t\t\t\t\t\treturn;\n\t\t\t\t\t\t}\n\n\t\t\t\t\t\t// Loop through all the added nodes.\n\t\t\t\t\t\twhile ( ii-- ) {\n\t\t\t\t\t\t\tnode = addedNodes[ ii ];\n\n\t\t\t\t\t\t\t// Node type 3 is a TEXT_NODE.\n\t\t\t\t\t\t\tif ( node.nodeType === 3 ) {\n\t\t\t\t\t\t\t\tif ( ! node.parentNode ) {\n\t\t\t\t\t\t\t\t\tcontinue;\n\t\t\t\t\t\t\t\t}\n\n\t\t\t\t\t\t\t\tif ( ie11 ) {\n\t\t\t\t\t\t\t\t\t/*\n\t\t\t\t\t\t\t\t\t * IE 11's implementation of MutationObserver is buggy.\n\t\t\t\t\t\t\t\t\t * It unnecessarily splits text nodes when it encounters a HTML\n\t\t\t\t\t\t\t\t\t * template interpolation symbol ( \"{{\", for example ). So, we\n\t\t\t\t\t\t\t\t\t * join the text nodes back together as a work-around.\n\t\t\t\t\t\t\t\t\t *\n\t\t\t\t\t\t\t\t\t * Node type 3 is a TEXT_NODE.\n\t\t\t\t\t\t\t\t\t */\n\t\t\t\t\t\t\t\t\twhile( node.nextSibling \u0026\u0026 3 === node.nextSibling.nodeType ) {\n\t\t\t\t\t\t\t\t\t\tnode.nodeValue = node.nodeValue + node.nextSibling.nodeValue;\n\t\t\t\t\t\t\t\t\t\tnode.parentNode.removeChild( node.nextSibling );\n\t\t\t\t\t\t\t\t\t}\n\t\t\t\t\t\t\t\t}\n\n\t\t\t\t\t\t\t\tnode = node.parentNode;\n\t\t\t\t\t\t\t}\n\n\t\t\t\t\t\t\tif ( test( node.textContent ) ) {\n\t\t\t\t\t\t\t\tparse( node );\n\t\t\t\t\t\t\t}\n\t\t\t\t\t\t}\n\t\t\t\t\t}\n\t\t\t\t} ).observe( document.body, {\n\t\t\t\t\tchildList: true,\n\t\t\t\t\tsubtree: true\n\t\t\t\t} );\n\t\t\t}\n\n\t\t\tparse( document.body );\n\t\t}\n\n\t\t/**\n\t\t * Tests if a text string contains emoji characters.\n\t\t *\n\t\t * @since 4.3.0\n\t\t *\n\t\t * @memberOf wp.emoji\n\t\t *\n\t\t * @param {string} text The string to test.\n\t\t *\n\t\t * @return {boolean} Whether the string contains emoji characters.\n\t\t */\n\t\tfunction test( text ) {\n\t\t\t// Single char. U+20E3 to detect keycaps. U+00A9 \"copyright sign\" and U+00AE \"registered sign\" not included.\n\t\t\tvar single = /[\\u203C\\u2049\\u20E3\\",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3110585759.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:16:18 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Mon, 30 Nov 2026 18:59:16 GMT\r\nETag: \"2258-6618301ac277a\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/javascript\r\nContent-Length: 8792\r\n\r\n/**\n * wp-emoji.js is used to replace emoji with images in browsers when the browser\n * doesn't support emoji natively.\n *\n * @output wp-includes/js/wp-emoji.js\n */\n\n( function( window, settings ) {\n\t/**\n\t * Replaces emoji with images when browsers don't support emoji.\n\t *\n\t * @since 4.2.0\n\t * @access private\n\t *\n\t * @class\n\t *\n\t * @see  Twitter Emoji library\n\t * @link https://github.com/twitter/twemoji\n\t *\n\t * @return {Object} The wpEmoji parse and test functions.\n\t */\n\tfunction wpEmoji() {\n\t\tvar MutationObserver = window.MutationObserver || window.WebKitMutationObserver || window.MozMutationObserver,\n\n\t\t// Compression and maintain local scope.\n\t\tdocument = window.document,\n\n\t\t// Private.\n\t\ttwemoji, timer,\n\t\tloaded = false,\n\t\tcount = 0,\n\t\tie11 = window.navigator.userAgent.indexOf( 'Trident/7.0' ) \u003e 0;\n\n\t\t/**\n\t\t * Detect if the browser supports SVG.\n\t\t *\n\t\t * @since 4.6.0\n\t\t * @private\n\t\t *\n\t\t * @see Modernizr\n\t\t * @link https://github.com/Modernizr/Modernizr/blob/master/feature-detects/svg/asimg.js\n\t\t *\n\t\t * @return {boolean} True if the browser supports svg, false if not.\n\t\t */\n\t\tfunction browserSupportsSvgAsImage() {\n\t\t\tif ( !! document.implementation.hasFeature ) {\n\t\t\t\treturn document.implementation.hasFeature( 'http://www.w3.org/TR/SVG11/feature#Image', '1.1' );\n\t\t\t}\n\n\t\t\t// document.implementation.hasFeature is deprecated. It can be presumed\n\t\t\t// if future browsers remove it, the browser will support SVGs as images.\n\t\t\treturn true;\n\t\t}\n\n\t\t/**\n\t\t * Runs when the document load event is fired, so we can do our first parse of\n\t\t * the page.\n\t\t *\n\t\t * Listens to all the DOM mutations and checks for added nodes that contain\n\t\t * emoji characters and replaces those with twitter emoji images.\n\t\t *\n\t\t * @since 4.2.0\n\t\t * @private\n\t\t */\n\t\tfunction load() {\n\t\t\tif ( loaded ) {\n\t\t\t\treturn;\n\t\t\t}\n\n\t\t\t// Ensure twemoji is available on the global window before proceeding.\n\t\t\tif ( typeof window.twemoji === 'undefined' ) {\n\t\t\t\t// Break if waiting for longer than 30 seconds.\n\t\t\t\tif ( count \u003e 600 ) {\n\t\t\t\t\treturn;\n\t\t\t\t}\n\n\t\t\t\t// Still waiting.\n\t\t\t\twindow.clearTimeout( timer );\n\t\t\t\ttimer = window.setTimeout( load, 50 );\n\t\t\t\tcount++;\n\n\t\t\t\treturn;\n\t\t\t}\n\n\t\t\ttwemoji = window.twemoji;\n\t\t\tloaded = true;\n\n\t\t\t// Initialize the mutation observer, which checks all added nodes for\n\t\t\t// replaceable emoji characters.\n\t\t\tif ( MutationObserver ) {\n\t\t\t\tnew MutationObserver( function( mutationRecords ) {\n\t\t\t\t\tvar i = mutationRecords.length,\n\t\t\t\t\t\taddedNodes, removedNodes, ii, node;\n\n\t\t\t\t\twhile ( i-- ) {\n\t\t\t\t\t\taddedNodes = mutationRecords[ i ].addedNodes;\n\t\t\t\t\t\tremovedNodes = mutationRecords[ i ].removedNodes;\n\t\t\t\t\t\tii = addedNodes.length;\n\n\t\t\t\t\t\t/*\n\t\t\t\t\t\t * Checks if an image has been replaced by a text element\n\t\t\t\t\t\t * with the same text as the alternate description of the replaced image.\n\t\t\t\t\t\t * (presumably because the image could not be loaded).\n\t\t\t\t\t\t * If it is, do absolutely nothing.\n\t\t\t\t\t\t *\n\t\t\t\t\t\t * Node type 3 is a TEXT_NODE.\n\t\t\t\t\t\t *\n\t\t\t\t\t\t * @link https://developer.mozilla.org/en-US/docs/Web/API/Node/nodeType\n\t\t\t\t\t\t */\n\t\t\t\t\t\tif (\n\t\t\t\t\t\t\tii === 1 \u0026\u0026 removedNodes.length === 1 \u0026\u0026\n\t\t\t\t\t\t\taddedNodes[0].nodeType === 3 \u0026\u0026\n\t\t\t\t\t\t\tremovedNodes[0].nodeName === 'IMG' \u0026\u0026\n\t\t\t\t\t\t\taddedNodes[0].data === removedNodes[0].alt \u0026\u0026\n\t\t\t\t\t\t\t'load-failed' === removedNodes[0].getAttribute( 'data-error' )\n\t\t\t\t\t\t) {\n\t\t\t\t\t\t\treturn;\n\t\t\t\t\t\t}\n\n\t\t\t\t\t\t// Loop through all the added nodes.\n\t\t\t\t\t\twhile ( ii-- ) {\n\t\t\t\t\t\t\tnode = addedNodes[ ii ];\n\n\t\t\t\t\t\t\t// Node type 3 is a TEXT_NODE.\n\t\t\t\t\t\t\tif ( node.nodeType === 3 ) {\n\t\t\t\t\t\t\t\tif ( ! node.parentNode ) {\n\t\t\t\t\t\t\t\t\tcontinue;\n\t\t\t\t\t\t\t\t}\n\n\t\t\t\t\t\t\t\tif ( ie11 ) {\n\t\t\t\t\t\t\t\t\t/*\n\t\t\t\t\t\t\t\t\t * IE 11's implementation of MutationObserver is buggy.\n\t\t\t\t\t\t\t\t\t * It unnecessarily splits text nodes when it encounters a HTML\n\t\t\t\t\t\t\t\t\t * template interpolation symbol ( \"{{\", for example ). So, we\n\t",
      "response_received": true,
      "response_size": 9052,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-includes/js/wp-emoji.js"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 29,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-includes/blocks/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-includes/blocks/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 85,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:16:18 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3711754249.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:16:18 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 173,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-includes/blocks/"
    },
    {
      "artifact_error": null,
      "body_size": 3821298,
      "duration_ms": 455,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-includes/js/dist/components.js",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-includes/js/dist/components.js HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 99,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:16:18 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Mon, 30 Nov 2026 18:59:17 GMT\r\nETag: \"3a4ef2-6618301ad505a\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/javascript\r\nContent-Length: 3821298\r\n\r\n(function() {\n\"use strict\";\nvar wp;\n(wp ||= {}).components = (() =\u003e {\n  var __create = Object.create;\n  var __defProp = Object.defineProperty;\n  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;\n  var __getOwnPropNames = Object.getOwnPropertyNames;\n  var __getProtoOf = Object.getPrototypeOf;\n  var __hasOwnProp = Object.prototype.hasOwnProperty;\n  var __esm = (fn, res) =\u003e function __init() {\n    return fn \u0026\u0026 (res = (0, fn[__getOwnPropNames(fn)[0]])(fn = 0)), res;\n  };\n  var __commonJS = (cb, mod) =\u003e function __require() {\n    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;\n  };\n  var __export = (target, all) =\u003e {\n    for (var name in all)\n      __defProp(target, name, { get: all[name], enumerable: true });\n  };\n  var __copyProps = (to, from2, except, desc) =\u003e {\n    if (from2 \u0026\u0026 typeof from2 === \"object\" || typeof from2 === \"function\") {\n      for (let key of __getOwnPropNames(from2))\n        if (!__hasOwnProp.call(to, key) \u0026\u0026 key !== except)\n          __defProp(to, key, { get: () =\u003e from2[key], enumerable: !(desc = __getOwnPropDesc(from2, key)) || desc.enumerable });\n    }\n    return to;\n  };\n  var __toESM = (mod, isNodeMode, target) =\u003e (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(\n    // If the importer is in node compatibility mode or this is not an ESM\n    // file that has been converted to a CommonJS file using a Babel-\n    // compatible transform (i.e. \"__esModule\" has not been set), then set\n    // \"default\" to the CommonJS \"module.exports\" for node compatibility.\n    isNodeMode || !mod || !mod.__esModule ? __defProp(target, \"default\", { value: mod, enumerable: true }) : target,\n    mod\n  ));\n  var __toCommonJS = (mod) =\u003e __copyProps(__defProp({}, \"__esModule\", { value: true }), mod);\n\n  // package-external:@wordpress/primitives\n  var require_primitives = __commonJS({\n    \"package-external:@wordpress/primitives\"(exports, module) {\n      module.exports = window.wp.primitives;\n    }\n  });\n\n  // package-external:@wordpress/i18n\n  var require_i18n = __commonJS({\n    \"package-external:@wordpress/i18n\"(exports, module) {\n      module.exports = window.wp.i18n;\n    }\n  });\n\n  // package-external:@wordpress/compose\n  var require_compose = __commonJS({\n    \"package-external:@wordpress/compose\"(exports, module) {\n      module.exports = window.wp.compose;\n    }\n  });\n\n  // package-external:@wordpress/element\n  var require_element = __commonJS({\n    \"package-external:@wordpress/element\"(exports, module) {\n      module.exports = window.wp.element;\n    }\n  });\n\n  // vendor-external:react\n  var require_react = __commonJS({\n    \"vendor-external:react\"(exports, module) {\n      module.exports = window.React;\n    }\n  });\n\n  // vendor-external:react/jsx-runtime\n  var require_jsx_runtime = __commonJS({\n    \"vendor-external:react/jsx-runtime\"(exports, module) {\n      module.exports = window.ReactJSXRuntime;\n    }\n  });\n\n  // node_modules/use-sync-external-store/cjs/use-sync-external-store-shim.development.js\n  var require_use_sync_external_store_shim_development = __commonJS({\n    \"node_modules/use-sync-external-store/cjs/use-sync-external-store-shim.development.js\"(exports) {\n      \"use strict\";\n      (function() {\n        function is(x2, y3) {\n          return x2 === y3 \u0026\u0026 (0 !== x2 || 1 / x2 === 1 / y3) || x2 !== x2 \u0026\u0026 y3 !== y3;\n        }\n        function useSyncExternalStore$2(subscribe2, getSnapshot) {\n          didWarnOld18Alpha || void 0 === React40.startTransition || (didWarnOld18Alpha = true, console.error(\n            \"You are using an outdated, pre-release alpha of React 18 that does not support useSyncExternalStore. The use-sync-external-store shim will not work correctly. Upgrade to a newer pre-release.\"\n          ));\n          var value = getSnapshot();\n          if (!didWarnUncachedGetSnapshot) {\n            var cachedValue = getSnapshot();\n            objectIs(value, cachedValue) || (console.error(\n              \"The result of getSnapshot should be cached to avoid an infinite loop\"\n            ), didWarnUncachedGetSnapshot = true);\n          }\n          cachedValue = useState78({\n            inst: { value, getSnapshot }\n          });\n          var inst = cachedValue[0].inst, forceUpdate = cachedValue[1];\n          useLayoutEffect25(\n            function() {\n              inst.value = value;\n              inst.getSnapshot = getSnapshot;\n              checkIfSnapshotChanged(inst) \u0026\u0026 forceUpdate({ inst });\n            },\n            [subscribe2, value, getSnapshot]\n          );\n          useEffect73(\n            function() {\n              checkIfSnapshotChanged(inst) \u0026\u0026 forceUpdate({ inst });\n              return subscribe2(function() {\n                checkIfSnapshotChanged(inst) \u0026\u0026 forceUpdate({ inst });\n              });\n            },\n            [subscribe2]\n          );\n          u",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1715135592.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:16:18 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Mon, 30 Nov 2026 18:59:17 GMT\r\nETag: \"3a4ef2-6618301ad505a\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/javascript\r\nContent-Length: 3821298\r\n\r\n(function() {\n\"use strict\";\nvar wp;\n(wp ||= {}).components = (() =\u003e {\n  var __create = Object.create;\n  var __defProp = Object.defineProperty;\n  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;\n  var __getOwnPropNames = Object.getOwnPropertyNames;\n  var __getProtoOf = Object.getPrototypeOf;\n  var __hasOwnProp = Object.prototype.hasOwnProperty;\n  var __esm = (fn, res) =\u003e function __init() {\n    return fn \u0026\u0026 (res = (0, fn[__getOwnPropNames(fn)[0]])(fn = 0)), res;\n  };\n  var __commonJS = (cb, mod) =\u003e function __require() {\n    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;\n  };\n  var __export = (target, all) =\u003e {\n    for (var name in all)\n      __defProp(target, name, { get: all[name], enumerable: true });\n  };\n  var __copyProps = (to, from2, except, desc) =\u003e {\n    if (from2 \u0026\u0026 typeof from2 === \"object\" || typeof from2 === \"function\") {\n      for (let key of __getOwnPropNames(from2))\n        if (!__hasOwnProp.call(to, key) \u0026\u0026 key !== except)\n          __defProp(to, key, { get: () =\u003e from2[key], enumerable: !(desc = __getOwnPropDesc(from2, key)) || desc.enumerable });\n    }\n    return to;\n  };\n  var __toESM = (mod, isNodeMode, target) =\u003e (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(\n    // If the importer is in node compatibility mode or this is not an ESM\n    // file that has been converted to a CommonJS file using a Babel-\n    // compatible transform (i.e. \"__esModule\" has not been set), then set\n    // \"default\" to the CommonJS \"module.exports\" for node compatibility.\n    isNodeMode || !mod || !mod.__esModule ? __defProp(target, \"default\", { value: mod, enumerable: true }) : target,\n    mod\n  ));\n  var __toCommonJS = (mod) =\u003e __copyProps(__defProp({}, \"__esModule\", { value: true }), mod);\n\n  // package-external:@wordpress/primitives\n  var require_primitives = __commonJS({\n    \"package-external:@wordpress/primitives\"(exports, module) {\n      module.exports = window.wp.primitives;\n    }\n  });\n\n  // package-external:@wordpress/i18n\n  var require_i18n = __commonJS({\n    \"package-external:@wordpress/i18n\"(exports, module) {\n      module.exports = window.wp.i18n;\n    }\n  });\n\n  // package-external:@wordpress/compose\n  var require_compose = __commonJS({\n    \"package-external:@wordpress/compose\"(exports, module) {\n      module.exports = window.wp.compose;\n    }\n  });\n\n  // package-external:@wordpress/element\n  var require_element = __commonJS({\n    \"package-external:@wordpress/element\"(exports, module) {\n      module.exports = window.wp.element;\n    }\n  });\n\n  // vendor-external:react\n  var require_react = __commonJS({\n    \"vendor-external:react\"(exports, module) {\n      module.exports = window.React;\n    }\n  });\n\n  // vendor-external:react/jsx-runtime\n  var require_jsx_runtime = __commonJS({\n    \"vendor-external:react/jsx-runtime\"(exports, module) {\n      module.exports = window.ReactJSXRuntime;\n    }\n  });\n\n  // node_modules/use-sync-external-store

... [truncated 22388 tokens, 102540 bytes and 1549 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

      module.exports = window.wp.primitives;
    }
  });

  // package-external:@wordpress/i18n
  var require_i18n = __commonJS({
    "package-external:@wordpress/i18n"(exports, module) {
      module.exports = window.wp.i18n;
    }
  });

  // package-external:@wordpress/compose
  var require_compose = __commonJS({
    "package-external:@wordpress/compose"(exports, module) {
      module.exports = window.wp.compose;
    }
  });

  // package-external:@wordpress/element
  var require_element = __commonJS({
    "package-external:@wordpress/element"(exports, module) {
      module.exports = window.wp.element;
    }
  });

  // vendor-external:react
  var require_react = __commonJS({
    "vendor-external:react"(exports, module) {
      module.exports = window.React;
    }
  });

  // vendor-external:react/jsx-runtime
  var require_jsx_runtime = __commonJS({
    "vendor-external:react/jsx-runtime"(exports, module) {
      module.exports = window.ReactJSXRuntime;
    }
  });

  // node_modules/use-sync-external-store/cjs/use-sync-external-store-shim.development.js
  var require_use_sync_external_store_shim_development = __commonJS({
    "node_modules/use-sync-external-store/cjs/use-sync-external-store-shim.development.js"(exports) {
      "use strict";
      (function() {
        function is(x2, y3) {
          return x2 === y3 && (0 !== x2 || 1 / x2 === 1 / y3) || x2 !== x2 && y3 !== y3;
        }
        function useSyncExternalStore$2(subscribe2, getSnapshot) {
          didWarnOld18Alpha || void 0 === React40.startTransition || (didWarnOld18Alpha = true, console.error(
            "You are using an outdated, pre-release alpha of React 18 that does not support useSyncExternalStore. The use-sync-external-store shim will not work correctly. Upgrade to a newer pre-release."
          ));
          var value = getSnapshot();
          if (!didWarnUncache

--- Request #4 ---
URL: http://127.0.0.1:32828/wp-admin/js/customize-controls.js
Path: /wp-admin/js/customize-controls.js
HTTPS: false
Status: 200
Size: 295905 bytes
Duration: 94ms
request #4 packet (preview):
GET /wp-admin/js/customize-controls.js HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2615344094.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:16:18 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Mon, 30 Nov 2026 18:59:17 GMT
ETag: "483e1-6618301b04df9"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/javascript
Content-Length: 295905

/**
 * @output wp-admin/js/customize-controls.js
 */

/* global _wpCustomizeHeader, _wpCustomizeBackground, _wpMediaViewsL10n, MediaElementPlayer, console, confirm */
(function( exports, $ ){
	var Container, focus, normalizedTransitionendEventName, api = wp.customize;

	var reducedMotionMediaQuery = window.matchMedia( '(prefers-reduced-motion: reduce)' );
	var isReducedMotion = reducedMotionMediaQuery.matches;
	reducedMotionMediaQuery.addEventListener( 'change' , function handleReducedMotionChange( event ) {
		isReducedMotion = event.matches;
	});

	api.OverlayNotification = api.Notification.extend(/** @lends wp.customize.OverlayNotification.prototype */{

		/**
		 * Whether the notification should show a loading spinner.
		 *
		 * @since 4.9.0
		 * @var {boolean}
		 */
		loading: false,

		/**
		 * A notification that is displayed in a full-screen overlay.
		 *
		 * @constructs wp.customize.OverlayNotification
		 * @augments   wp.customize.Notification
		 *
		 * @since 4.9.0
		 *
		 * @param {string} code - Code.
		 * @param {Object} params - Params.
		 */
		initialize: function( code, params ) {
			var notification = this;
			api.Notification.prototype.initialize.call( notification, code, params );
			notification.containerClasses += ' notification-overlay';
			if ( notification.loading ) {
				notification.containerClasses += ' notification-loading';
			}
		},

		/**
		 * Render notification.
		 *
		 * @since 4.9.0
		 *
		 * @return {jQuery} Notification container.
		 */
		render: function() {
			var li = api.Notification.prototype.render.call( this );
			li.on( 'keydown', _.bind( this.handleEscape, this ) );
			return li;
		},

		/**
		 * Stop propagation on escape key presses, but also dismiss notification if it is dismissible.
		 *
		 * @since 4.9.0
		 *
		 * @param {jQuery.Event} event - Event.
		 * @return {void}
		 */
		handleEscape: function( event ) {
			var notification = this;
			if ( 27 === event.which ) {
				event.stopPropagation();
				if ( notification.dismissible && notification.parent ) {
					notification.parent.remove( notification.code );
				}
			}
		}
	});

	api.Notifications = api.Values.extend(/** @lends wp.customize.Notifications.prototype */{

		/**
		 * Whether the alternative style should be used.
		 *
		 * @since 4.9.0
		 * @type {boolean}
		 */
		alt: false,

		/**
		 * The default constructor for items of the collection.
		 *
		 * @since 4.9.0
		 * @type {object}
		 */
		defaultConstructor: api.Notification,

		/**
		 * A collection of observable notifications.
		 *
		 * @since 4.9.0
		 *
		 * @constructs wp.customize.Notifications
		 * @augments   wp.customize.Values
		 *
		 * @param {Object}  options - Options.
		 * @param {jQuery}  [options.container] - Container element for notifications. This can be injected later.
		 * @param {boolean} [options.alt] - Whether alternative style should be used when rendering notifications.
		 *
		 * @return {void}
		 */
		initialize: function( options ) {
			var collection = this;

			api.Values.prototype.initialize.call( collection, options );

			_.bindAll( collection, 'constrainFocus' );

			// Keep track of the order in which the notifications were added for sorting purposes.
			collection._addedIncrement = 0;
			collection._addedOrder = {};

			// Trigger change event when notification is added or removed.
			collection.bind( 'add', function( notification ) {
				collection.trigger( 'change', notification );
			});
			collection.bind( 'removed', function( notification ) {
				collection.trigger( 'change', notification );
			});
		},

		/**
		 * Get the number of notifications added.
		 *
		 * @since 4.9.0
		 * @return {number} Count of notifications.
		 */
		count: function() {
			return _.size( this._value );
		},

		/**
		 * Add notification to the collection.
		 *
		 * @since 4.9.0
		

--- Request #5 ---
URL: http://127.0.0.1:32828/wp-includes/sitemaps/providers/
Path: /wp-includes/sitemaps/providers/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 4ms
request #5 packet (preview):
GET /wp-includes/sitemaps/providers/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3986565123.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:16:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #6 ---
URL: http://127.0.0.1:32828/wp-includes/ID3/
Path: /wp-includes/ID3/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 73ms
request #6 packet (preview):
GET /wp-includes/ID3/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3117631279.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:16:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #7 ---
URL: http://127.0.0.1:32828/wp-includes/js/plupload/
Path: /wp-includes/js/plupload/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 70ms
request #7 packet (preview):
GET /wp-includes/js/plupload/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4089022465.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:16:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #8 ---
URL: http://127.0.0.1:32828/wp-includes/rest-api/
Path: /wp-includes/rest-api/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 57ms
request #8 packet (preview):
GET /wp-includes/rest-api/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2518902257.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:16:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #9 ---
URL: http://127.0.0.1:32828/wp-includes/blocks/latest-comments/
Path: /wp-includes/blocks/latest-comments/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 367ms
request #9 packet (preview):
GET /wp-includes/blocks/latest-comments/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2990959878.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:16:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #10 ---
URL: http://127.0.0.1:32828/wp-includes/Text/Diff/
Path: /wp-includes/Text/Diff/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 370ms
request #10 packet (preview):
GET /wp-includes/Text/Diff/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-993148284.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:16:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #11 ---
URL: http://127.0.0.1:32828/wp-includes/random_compat/
Path: /wp-includes/random_compat/
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 367ms
request #11 packet (preview):
GET /wp-includes/random_compat/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-857936534.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:16:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #12 ---
URL: http://127.0.0.1:32828/wp-includes/js/codemirror/
Path: /wp-includes/js/codemirror/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 370ms
request #12 packet (preview):
GET /wp-includes/js/codemirror/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1336497071.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:16:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #13 ---
URL: http://127.0.0.1:32828/wp-admin/about.php
Path: /wp-admin/about.php
HTTPS: false
Status: 302
Size: 0 bytes
Duration: 40ms
request #13 packet (preview):
GET /wp-admin/about.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-11540767.txt
Response:
HTTP/1.1 302 Found
Date: Mon, 30 Nov 2026 19:16:18 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://localhost/wp-login.php?redirect_to=http%3A%2F%2F127.0.0.1%3A32828%2Fwp-admin%2Fabout.php&reauth=1
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #14 ---
URL: http://127.0.0.1:32828/wp-includes/certificates/
Path: /wp-includes/certificates/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 12ms
request #14 packet (preview):
GET /wp-includes/certificates/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2014419418.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:16:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #15 ---
URL: http://127.0.0.1:32828/wp-includes/images/media/archive.png
Path: /wp-includes/images/media/archive.png
HTTPS: false
Status: 200
Size: 417 bytes
Duration: 13ms
request #15 packet (preview):
GET /wp-includes/images/media/archive.png HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-978813314.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:16:18 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Tue, 05 May 2026 09:19:25 GMT
ETag: "1a1-6510e8b140140"
Accept-Ranges: bytes
Content-Type: image/png
Content-Length: 417

\x89PNG
\x1a
\x00\x00\x00IHDR\x00\x00\x000\x00\x00\x00@\x08\x00\x00\x00\x00yK\xab\x9a\x00\x00\x00\x02tRNS\x00\xff[\x91"\xb5\x00\x00\x01ZIDATH\xc7\xed\xd5\xcfK\x02A\x14\x07p\xff\xfc\xb7\xb8\x19\x91\x90\xc6걣`\x07\x0f]:\xec\x8aB'/\x12\xe4\x12\x18A\x84\x16\xe5\xa5\xc9\xcdo\x87q\xd7\xf9\xb1\xeb\xbc9\x04	\xceew`?̼y_vj\xe4\x18	\xf4Q#O\xe1\x06\x86`\x00]8Al\x08'\x80!,\x90F\x060\x84\x05\xb0\x994u\xa0\x1b\x00"nhsM\x94\x01`5\x08\xb4\xb9"x@\x11\xa5[J\x8c-\xa9bO\xd1Q\xaa\x80B\xd8\xc7ڑ\xcf\xe6d\x03\x15䢢q\x8dX\x00:؊R\x10V\x80\x05\xa4p\x02sTm)\x11\\x90g)/\xda	v\xc7\xdaIy\xc0\xc8\x12\x07h\xd1\xf8\x13\xa0eɣ\xe8\x88W\xb4\x99%n\xe3b\xe1\xd3i\xefh\x1c\xb3t\xcc\xd2ad\x89\xe8³\xe8\xf3\xec\xee\xcc'K\xd4\x03\xbenC~\xe3h\x00\x1f\xd7\x01\x1b\xcc\xe5\xbf\xfd\xe5\x8a	\x02\x91_\x07]\x1e\xb8,\xee\x8f\x11\x0f\xf4\xf0\xce\x03c\x00\xcb\xe1pQ\xb5'<\x00\xb3:Q}&\xef47X\x02m"\xa26\xf0\xc4\x02?\xc8\xe4K\x865\x88\xed
-\x00'\x1c\xf0\xb8\xabᓵB\x0f\xc0B\x9e҈\x17\x8diއ\xb7S\x1e\x08\xef\xe5\xf7\xaf-f\xf8\x88\xfa\xf3\xf5\xf7\xf3MHl\xb0w\xfcC\xf0\x1dKE\xa9\x9c*\x85\xc9\x00\x00\x00\x00IEND\xaeB`\x82

--- Request #16 ---
URL: http://127.0.0.1:32828/wp-includes/blocks/file/block.json
Path: /wp-includes/blocks/file/block.json
HTTPS: false
Status: 200
Size: 1880 bytes
Duration: 12ms
request #16 packet (preview):
GET /wp-includes/blocks/file/block.json HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2090466034.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:16:18 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Mon, 30 Nov 2026 18:59:16 GMT
ETag: "758-6618301a9a6db"
Accept-Ranges: bytes
Content-Type: application/json
Content-Length: 1880

{
	"$schema": "https://schemas.wp.org/trunk/block.json",
	"apiVersion": 3,
	"name": "core/file",
	"title": "File",
	"category": "media",
	"description": "Add a link to a downloadable file.",
	"keywords": [ "document", "pdf", "download" ],
	"textdomain": "default",
	"attributes": {
		"id": {
			"type": "number"
		},
		"blob": {
			"type": "string",
			"role": "local"
		},
		"href": {
			"type": "string",
			"role": "content"
		},
		"fileId": {
			"type": "string",
			"source": "attribute",
			"selector": "a:not([download])",
			"attribute": "id"
		},
		"fileName": {
			"type": "rich-text",
			"source": "rich-text",
			"selector": "a:not([download])",
			"role": "content"
		},
		"textLinkHref": {
			"type": "string",
			"source": "attribute",
			"selector": "a:not([download])",
			"attribute": "href",
			"role": "content"
		},
		"textLinkTarget": {
			"type": "string",
			"source": "attribute",
			"selector": "a:not([download])",
			"attribute": "target"
		},
		"showDownloadButton": {
			"type": "boolean",
			"default": true
		},
		"downloadButtonText": {
			"type": "rich-text",
			"source": "rich-text",
			"selector": "a[download]",
			"role": "content"
		},
		"displayPreview": {
			"type": "boolean"
		},
		"previewHeight": {
			"type": "number",
			"default": 600
		}
	},
	"supports": {
		"anchor": true,
		"align": true,
		"spacing": {
			"margin": true,
			"padding": true
		},
		"color": {
			"gradients": true,
			"link": true,
			"text": false,
			"__experimentalDefaultControls": {
				"background": true,
				"link": true
			}
		},
		"__experimentalBorder": {
			"radius": true,
			"color": true,
			"width": true,
			"style": true,
			"__experimentalDefaultControls": {
				"radius": true,
				"color": true,
				"width": true,
				"style": true
			}
		},
		"interactivity": true
	},
	"editorStyle": "wp-block-file-editor",
	"style": "wp-block-file"
}


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /wp-includes/js/wp-emoji.js | 200 | 8792 | 26ms | 
2 | /wp-includes/blocks/ | 200 | 0 | 29ms | 
3 | /wp-includes/js/dist/components.js | 200 | 3821298 | 455ms | 
4 | /wp-admin/js/customize-controls.js | 200 | 295905 | 94ms | 
5 | /wp-includes/sitemaps/providers/ | 403 | 317 | 4ms | 
6 | /wp-includes/ID3/ | 403 | 317 | 73ms | 
7 | /wp-includes/js/plupload/ | 403 | 317 | 70ms | 
8 | /wp-includes/rest-api/ | 403 | 317 | 57ms | 
9 | /wp-includes/blocks/latest-comments/ | 403 | 317 | 367ms | 
10 | /wp-includes/Text/Diff/ | 403 | 317 | 370ms | 
11 | /wp-includes/random_compat/ | 404 | 314 | 367ms | 
12 | /wp-includes/js/codemirror/ | 403 | 317 | 370ms | 
13 | /wp-admin/about.php | 302 | 0 | 40ms | 
14 | /wp-includes/certificates/ | 403 | 317 | 12ms | 
15 | /wp-includes/images/media/archive.png | 200 | 417 | 13ms | 
16 | /wp-includes/blocks/file/block.json | 200 | 1880 | 12ms | 

[info] multi-packet summary: requests=16, sent=16, responses=16, filtered=0, errors=0, status=map[200:6 302:1 403:8 404:1]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/56_do_http_request_fingerprint_wp_files/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/56_do_http_request_fingerprint_wp_files/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/56_do_http_request_fingerprint_wp_files/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/56_do_http_request_fingerprint_wp_files/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/56_do_http_request_fingerprint_wp_files/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/56_do_http_request_fingerprint_wp_files/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/56_do_http_request_fingerprint_wp_files/manifest.json)
