WEEK ?= 01
GROUP ?= 433
STUDENT_ID ?= s19
export GROUP
export STUDENT_ID

.PHONY: test

test:
	@if find weeks/week-$(WEEK)/tests -name '*.go' -print -quit | grep -q .; then \
		go test ./weeks/week-$(WEEK)/tests; \
	else \
		PYTEST_DISABLE_PLUGIN_AUTOLOAD=1 pytest weeks/week-$(WEEK)/tests; \
	fi
