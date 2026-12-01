package dsl

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dop251/goja"
)

var stepPrefixPattern = regexp.MustCompile(`@(js|java):`)
var javaReplacePattern = regexp.MustCompile(`^string\.replace\('([^']*)','([^']*)'\)$`)

const jsPolyfills = `
if (!String.prototype.replaceAll) {
  String.prototype.replaceAll = function(search, replacement) {
    if (search instanceof RegExp) {
      if (!search.global) throw new TypeError("replaceAll must be called with a global RegExp");
      return this.replace(search, replacement);
    }
    return this.split(search).join(replacement);
  };
}
if (!String.prototype.matchAll) {
  String.prototype.matchAll = function(re) {
    var flags = re.flags || '';
    if (flags.indexOf('g') === -1) flags += 'g';
    var copy = new RegExp(re.source, flags);
    var res = [];
    var m;
    while ((m = copy.exec(this)) !== null) {
      res.push(m);
      if (m[0] === '') copy.lastIndex++;
    }
    return res;
  };
}
`

type Step struct {
	Lang string
	Code string
}

type ParsedResult struct {
	Init  string
	Steps []Step
}

func Parse(input string) ParsedResult {
	res := ParsedResult{}
	if input == "" {
		return res
	}
	locs := stepPrefixPattern.FindAllStringSubmatchIndex(input, -1)
	if len(locs) == 0 {
		res.Init = input
		return res
	}
	res.Init = input[:locs[0][0]]
	for i, loc := range locs {
		lang := input[loc[2]:loc[3]]
		codeStart := loc[1]
		codeEnd := len(input)
		if i+1 < len(locs) {
			codeEnd = locs[i+1][0]
		}
		res.Steps = append(res.Steps, Step{
			Lang: lang,
			Code: strings.TrimSpace(input[codeStart:codeEnd]),
		})
	}
	return res
}

func Run(dslInput string, initialContext string, hasInitial bool) (string, error) {
	parsed := Parse(dslInput)
	result := strings.TrimSpace(parsed.Init)
	if hasInitial {
		result = initialContext
	}

	for _, step := range parsed.Steps {
		var err error
		switch step.Lang {
		case "js":
			result, err = execJS(result, step.Code)
		case "java":
			result, err = execJavaCompat(result, step.Code)
		default:
			return "", fmt.Errorf("不支持的 DSL 引擎: %s", step.Lang)
		}
		if err != nil {
			return "", err
		}
	}
	return result, nil
}

func execJS(input, code string) (string, error) {
	vm := goja.New()
	timer := time.AfterFunc(5*time.Second, func() {
		vm.Interrupt("js execution timeout")
	})
	defer timer.Stop()

	if _, err := vm.RunString(jsPolyfills); err != nil {
		return "", fmt.Errorf("js polyfill error: %w", err)
	}
	script := fmt.Sprintf("function func(r) {\n%s;\nreturn r;\n}", code)
	if _, err := vm.RunString(script); err != nil {
		return "", fmt.Errorf("js compile error: %w", err)
	}
	fn, ok := goja.AssertFunction(vm.Get("func"))
	if !ok {
		return "", fmt.Errorf("js func not found")
	}
	val, err := fn(goja.Undefined(), vm.ToValue(input))
	if err != nil {
		return "", fmt.Errorf("js exec error: %w", err)
	}
	if val == nil || goja.IsUndefined(val) || goja.IsNull(val) {
		return "", nil
	}
	return val.String(), nil
}

func execJavaCompat(input, code string) (string, error) {
	if code == "base64.decode()" {
		var out strings.Builder
		for _, line := range strings.Split(input, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			decoded, err := base64.StdEncoding.DecodeString(trimmed)
			if err != nil {
				decoded, err = base64.RawStdEncoding.DecodeString(trimmed)
				if err != nil {
					return "", fmt.Errorf("base64 decode error: %w", err)
				}
			}
			out.Write(decoded)
		}
		return out.String(), nil
	}

	if m := javaReplacePattern.FindStringSubmatch(code); len(m) == 3 {
		re, err := regexp.Compile(m[1])
		if err != nil {
			return strings.ReplaceAll(input, m[1], m[2]), nil
		}
		return re.ReplaceAllString(input, m[2]), nil
	}

	return input, nil
}
