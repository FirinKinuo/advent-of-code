# Advent of Code runner.
#
#   make <year>               run every day of the year         (make 2025)
#   make <year>_<day>         run a single day                  (make 2025_01)
#   make <year>_<day>_test    run a single day with test.txt    (make 2025_11_test)
#
# Days are discovered automatically from <year>/day<NN>_<name>/<name>.go,

GO_RUN  := CGO_ENABLED=0 go run -ldflags "-s -w"
GO_TEST := AOC_INPUT=test.txt $(GO_RUN)

dir_path  = $(patsubst %/,%,$(1))
dir_year  = $(firstword $(subst /, ,$(call dir_path,$(1))))
dir_name  = $(lastword $(subst /, ,$(call dir_path,$(1))))
day_num   = $(patsubst day%,%,$(firstword $(subst _, ,$(call dir_name,$(1)))))
day_target = $(call dir_year,$(1))_$(call day_num,$(1))

DAY_DIRS := $(sort $(dir $(wildcard 20[0-9][0-9]/day*/*.go)))
YEARS    := $(sort $(foreach d,$(DAY_DIRS),$(call dir_year,$(d))))

year_targets = $(strip $(foreach d,$(DAY_DIRS),$(if $(filter $(1)/%,$(d)),$(call day_target,$(d)))))

define DAY_RULE
.PHONY: $(call day_target,$(1))
$(call day_target,$(1)):
	$$(GO_RUN) $(call dir_path,$(1))/$(call dir_name,$(1)).go
endef

$(foreach d,$(DAY_DIRS),$(eval $(call DAY_RULE,$(d))))

define DAY_TEST_RULE
.PHONY: $(call day_target,$(1))_test
$(call day_target,$(1))_test:
	$$(GO_TEST) $(call dir_path,$(1))/$(call dir_name,$(1)).go
endef

$(foreach d,$(DAY_DIRS),$(eval $(call DAY_TEST_RULE,$(d))))

define YEAR_RULE
.PHONY: $(1)
$(1): $(call year_targets,$(1))
endef

$(foreach y,$(YEARS),$(eval $(call YEAR_RULE,$(y))))

.DEFAULT_GOAL := $(lastword $(YEARS))
