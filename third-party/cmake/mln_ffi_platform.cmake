# Overlay for maplibre-native-ffi. The vendored validator accepts x86_64 and
# aarch64 on Linux; Sailfish i486 and armv7hl report i686 and armv7l.
include("${CMAKE_CURRENT_LIST_DIR}/../maplibre-native-ffi/cmake/mln_ffi_platform.cmake")

function(mln_ffi_validate_platform)
  if(NOT CMAKE_SYSTEM_NAME MATCHES "^(Linux|FreeBSD)$")
    return()
  endif()

  if(CMAKE_SYSTEM_PROCESSOR MATCHES "^(AMD64|x86_64)$")
    set(MLN_FFI_DETECTED_ARCHITECTURE x64)
  elseif(CMAKE_SYSTEM_PROCESSOR MATCHES "^(aarch64|arm64)$")
    set(MLN_FFI_DETECTED_ARCHITECTURE arm64)
  elseif(CMAKE_SYSTEM_PROCESSOR MATCHES "^(i486|i686|i386)$")
    set(MLN_FFI_DETECTED_ARCHITECTURE i686)
  elseif(CMAKE_SYSTEM_PROCESSOR MATCHES "^(armv7l|armv7hl|armv7)$")
    set(MLN_FFI_DETECTED_ARCHITECTURE armv7)
  elseif(CMAKE_SYSTEM_PROCESSOR MATCHES "^(riscv64|loongarch64)$")
    set(MLN_FFI_DETECTED_ARCHITECTURE "${CMAKE_SYSTEM_PROCESSOR}")
  else()
    message(
      FATAL_ERROR
        "Unsupported ${CMAKE_SYSTEM_NAME} architecture: ${CMAKE_SYSTEM_PROCESSOR}"
    )
  endif()
  if(NOT MLN_FFI_TARGET_ARCHITECTURE STREQUAL MLN_FFI_DETECTED_ARCHITECTURE)
    message(
      FATAL_ERROR
        "${CMAKE_SYSTEM_NAME} preset targets ${MLN_FFI_TARGET_ARCHITECTURE}, but the compiler targets ${MLN_FFI_DETECTED_ARCHITECTURE} (${CMAKE_SYSTEM_PROCESSOR})"
    )
  endif()
  if(MLN_FFI_RUST_TARGET MATCHES "^x86_64-")
    set(MLN_FFI_RUST_ARCHITECTURE x64)
  elseif(MLN_FFI_RUST_TARGET MATCHES "^aarch64-")
    set(MLN_FFI_RUST_ARCHITECTURE arm64)
  elseif(MLN_FFI_RUST_TARGET MATCHES "^i686-")
    set(MLN_FFI_RUST_ARCHITECTURE i686)
  elseif(MLN_FFI_RUST_TARGET MATCHES "^armv7-")
    set(MLN_FFI_RUST_ARCHITECTURE armv7)
  elseif(MLN_FFI_RUST_TARGET MATCHES "^riscv64[a-z]*-")
    set(MLN_FFI_RUST_ARCHITECTURE riscv64)
  elseif(MLN_FFI_RUST_TARGET MATCHES "^loongarch64-")
    set(MLN_FFI_RUST_ARCHITECTURE loongarch64)
  else()
    message(
      FATAL_ERROR
        "Unsupported ${CMAKE_SYSTEM_NAME} Rust target: ${MLN_FFI_RUST_TARGET}")
  endif()
  if(NOT MLN_FFI_RUST_ARCHITECTURE STREQUAL MLN_FFI_DETECTED_ARCHITECTURE)
    message(
      FATAL_ERROR
        "${CMAKE_SYSTEM_NAME} preset targets Rust ${MLN_FFI_RUST_TARGET}, but the compiler targets ${MLN_FFI_DETECTED_ARCHITECTURE} (${CMAKE_SYSTEM_PROCESSOR})"
    )
  endif()
endfunction()
