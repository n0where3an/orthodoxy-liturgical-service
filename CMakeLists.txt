cmake_minimum_required(VERSION 3.20)

# CMake drives the Go toolchain: the binaries are built by `go build`, the
# tests run by `go test` through CTest. Go's own build cache does the
# incremental work; CMake only decides when to call it.
#
#   cmake -S . -B build
#   cmake --build build                # build/bin/liturgy, build/bin/hipcat
#   ctest --test-dir build             # go test ./...
#   cmake --build build --target vet   # go vet ./...
#   cmake --install build              # /opt/orthodoxy-liturgical-service
#   cmake --build build --target deploy-web  # publish static files only
#
# Installed layout:
#   bin/   liturgy-admin, liturgy-web, liturgy, hipcat
#   conf/  liturgy.env (DATABASE_URL etc.; created from .env.example once,
#          never overwritten), data/ (templates, rules, i18n, calendar)
#   postgres/  PostgreSQL data directory (the container's volume, doc/pgsql.md)
project(orthodoxy-liturgical-service LANGUAGES NONE)

if(CMAKE_INSTALL_PREFIX_INITIALIZED_TO_DEFAULT)
  set(CMAKE_INSTALL_PREFIX /opt/orthodoxy-liturgical-service CACHE PATH "Install prefix" FORCE)
endif()

find_program(GO_EXECUTABLE go REQUIRED)

# The Go version the module requires (the `go` line of go.mod).
file(STRINGS "${CMAKE_SOURCE_DIR}/go.mod" _go_line REGEX "^go [0-9.]+$")
string(REGEX REPLACE "^go " "" GO_MIN_VERSION "${_go_line}")
execute_process(
  COMMAND "${GO_EXECUTABLE}" env GOVERSION
  OUTPUT_VARIABLE _go_version
  OUTPUT_STRIP_TRAILING_WHITESPACE
  COMMAND_ERROR_IS_FATAL ANY)
string(REGEX REPLACE "^go" "" GO_VERSION "${_go_version}")
if(GO_VERSION VERSION_LESS GO_MIN_VERSION)
  message(FATAL_ERROR "Go ${GO_MIN_VERSION} or newer is required (go.mod), found ${GO_VERSION} at ${GO_EXECUTABLE}")
endif()
message(STATUS "Go ${GO_VERSION}: ${GO_EXECUTABLE}")

if(NOT CMAKE_BUILD_TYPE AND NOT CMAKE_CONFIGURATION_TYPES)
  set(CMAKE_BUILD_TYPE Release CACHE STRING "Build type: Release or Debug" FORCE)
endif()

set(GO_BUILD_FLAGS "" CACHE STRING "Extra flags for go build (e.g. -race)")
set(GO_TEST_FLAGS "" CACHE STRING "Extra flags for go test (e.g. -short -count=1)")
separate_arguments(_go_build_flags UNIX_COMMAND "${GO_BUILD_FLAGS}")
separate_arguments(_go_test_flags UNIX_COMMAND "${GO_TEST_FLAGS}")

# Release: reproducible paths, no symbol table. Debug: no optimisation or
# inlining, for delve.
set(_go_mode_flags
  "$<$<CONFIG:Release>:-trimpath>"
  "$<$<CONFIG:Release>:-ldflags=-s -w>"
  "$<$<CONFIG:Debug>:-gcflags=all=-N -l>")

# Everything go build reads: sources, embedded files, module files. A new
# file is picked up on the next build (CONFIGURE_DEPENDS re-globs).
file(GLOB_RECURSE GO_SOURCES CONFIGURE_DEPENDS
  "${CMAKE_SOURCE_DIR}/cmd/*.go"
  "${CMAKE_SOURCE_DIR}/cmd/liturgy-web/static/*"
  "${CMAKE_SOURCE_DIR}/calendar/*.go"
  "${CMAKE_SOURCE_DIR}/internal/*.go"
  "${CMAKE_SOURCE_DIR}/internal/*.sql")
list(FILTER GO_SOURCES EXCLUDE REGEX "_test\\.go$")
list(APPEND GO_SOURCES "${CMAKE_SOURCE_DIR}/go.mod" "${CMAKE_SOURCE_DIR}/go.sum")

set(GO_COMMANDS liturgy-admin liturgy-web liturgy hipcat)
foreach(cmd IN LISTS GO_COMMANDS)
  set(_out "${CMAKE_BINARY_DIR}/bin/${cmd}${CMAKE_EXECUTABLE_SUFFIX}")
  add_custom_command(
    OUTPUT "${_out}"
    COMMAND "${GO_EXECUTABLE}" build ${_go_mode_flags} ${_go_build_flags}
            -o "${_out}" "./cmd/${cmd}"
    WORKING_DIRECTORY "${CMAKE_SOURCE_DIR}"
    DEPENDS ${GO_SOURCES}
    COMMENT "go build ./cmd/${cmd}"
    COMMAND_EXPAND_LISTS
    VERBATIM)
  add_custom_target(${cmd} ALL DEPENDS "${_out}")
  install(PROGRAMS "${_out}" DESTINATION bin)
endforeach()

# liturgy finds <prefix>/conf next to <prefix>/bin by itself: data/ when the
# current directory has none, liturgy.env after ./.env.
install(DIRECTORY "${CMAKE_SOURCE_DIR}/data" DESTINATION conf)
install(CODE "set(_env_example \"${CMAKE_SOURCE_DIR}/.env.example\")")
install(CODE [[
  set(_env "$ENV{DESTDIR}${CMAKE_INSTALL_PREFIX}/conf/liturgy.env")
  if(NOT EXISTS "${_env}")
    message(STATUS "Installing: ${_env} (from .env.example, edit it)")
    file(COPY_FILE "${_env_example}" "${_env}")
    file(CHMOD "${_env}" PERMISSIONS OWNER_READ OWNER_WRITE)
  else()
    message(STATUS "Keeping: ${_env}")
  endif()
]])

set(WEB_ROOT "/var/www/orthodoxy-liturgical-service" CACHE PATH
  "Document root for the liturgy website")
install(DIRECTORY "${CMAKE_SOURCE_DIR}/cmd/liturgy-web/static/"
  DESTINATION "${WEB_ROOT}"
  COMPONENT web EXCLUDE_FROM_ALL)
add_custom_target(deploy-web
  COMMAND "${CMAKE_COMMAND}" --install "${CMAKE_BINARY_DIR}" --component web
  COMMENT "Publishing static files to ${WEB_ROOT}"
  VERBATIM)

add_custom_target(vet
  COMMAND "${GO_EXECUTABLE}" vet ./...
  WORKING_DIRECTORY "${CMAKE_SOURCE_DIR}"
  VERBATIM)

# gofmt ships next to go.
get_filename_component(_go_bin_dir "${GO_EXECUTABLE}" REALPATH)
get_filename_component(_go_bin_dir "${_go_bin_dir}" DIRECTORY)
find_program(GOFMT_EXECUTABLE gofmt HINTS "${_go_bin_dir}")
if(GOFMT_EXECUTABLE)
  add_custom_target(fmt-check
    COMMAND sh -c "out=$(\"$1\" -l cmd calendar internal) && test -z \"$out\" || { echo \"needs gofmt:\"; echo \"$out\"; exit 1; }" sh "${GOFMT_EXECUTABLE}"
    WORKING_DIRECTORY "${CMAKE_SOURCE_DIR}"
    VERBATIM)
endif()

# The corpus sources: RAR archives -> var/orthlib, Coverdale PDF ->
# var/english, German service books -> var/german, st-sergius.org books ->
# var/st-sergius. They read ORTHLIB_DIR / ENG_PRAYER_DIR / DE_PRAYER_DIR /
# ST_SERGIUS_DIR from the environment.
add_custom_target(extract-orthlib
  COMMAND "${CMAKE_SOURCE_DIR}/scripts/extract-orthlib.sh"
  WORKING_DIRECTORY "${CMAKE_SOURCE_DIR}"
  USES_TERMINAL VERBATIM)
add_custom_target(extract-english
  COMMAND "${CMAKE_SOURCE_DIR}/scripts/extract-english.sh"
  WORKING_DIRECTORY "${CMAKE_SOURCE_DIR}"
  USES_TERMINAL VERBATIM)
add_custom_target(extract-st-sergius
  COMMAND "${CMAKE_SOURCE_DIR}/scripts/extract-st-sergius.sh"
  WORKING_DIRECTORY "${CMAKE_SOURCE_DIR}"
  USES_TERMINAL VERBATIM)
add_custom_target(extract-german
  COMMAND "${CMAKE_SOURCE_DIR}/scripts/extract-german.sh"
  WORKING_DIRECTORY "${CMAKE_SOURCE_DIR}"
  USES_TERMINAL VERBATIM)

enable_testing()
add_test(NAME go-test
  COMMAND "${GO_EXECUTABLE}" test ${_go_test_flags} ./...
  WORKING_DIRECTORY "${CMAKE_SOURCE_DIR}")
#EOF
