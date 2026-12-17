#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <cstdint>
#include <cstring>

// 纯单机离线修复：将 wininet.dll 的联网状态查询直接返回离线(FALSE)，
// 消除 Windows 11 下每 5 秒同步刷盘 70ms 导致的主线程顿挫。

static BOOL WINAPI Fake_InternetGetConnectedState(LPDWORD lpdwFlags, DWORD /*dwReserved*/) {
    if (lpdwFlags) {
        *lpdwFlags = 0;
    }
    SetLastError(0);
    return FALSE;
}

static BOOL WINAPI Fake_InternetGetConnectedStateExW(
    LPDWORD lpdwFlags, LPWSTR lpszConnectionName, DWORD cchNameLen, DWORD /*dwReserved*/) {
    if (lpdwFlags) {
        *lpdwFlags = 0;
    }
    if (lpszConnectionName && cchNameLen > 0) {
        lpszConnectionName[0] = L'\0';
    }
    SetLastError(0);
    return FALSE;
}

static BOOL WINAPI Fake_InternetGetConnectedStateExA(
    LPDWORD lpdwFlags, LPSTR lpszConnectionName, DWORD cchNameLen, DWORD /*dwReserved*/) {
    if (lpdwFlags) {
        *lpdwFlags = 0;
    }
    if (lpszConnectionName && cchNameLen > 0) {
        lpszConnectionName[0] = '\0';
    }
    SetLastError(0);
    return FALSE;
}

// 写入 x64 12 字节绝对跳转: mov rax, target; jmp rax
static bool PatchFunctionJump(void* targetFunc, void* detourFunc) {
    if (!targetFunc || !detourFunc) {
        return false;
    }

    uint8_t patch[12];
    patch[0] = 0x48;
    patch[1] = 0xB8;
    uint64_t addr = reinterpret_cast<uint64_t>(detourFunc);
    std::memcpy(&patch[2], &addr, sizeof(addr));
    patch[10] = 0xFF;
    patch[11] = 0xE0;

    DWORD oldProtect = 0;
    if (!VirtualProtect(targetFunc, sizeof(patch), PAGE_EXECUTE_READWRITE, &oldProtect)) {
        return false;
    }

    std::memcpy(targetFunc, patch, sizeof(patch));
    FlushInstructionCache(GetCurrentProcess(), targetFunc, sizeof(patch));

    DWORD dummy = 0;
    VirtualProtect(targetFunc, sizeof(patch), oldProtect, &dummy);
    return true;
}

static void ApplyPatches(HMODULE hWinInet) {
    if (!hWinInet) {
        return;
    }
    PatchFunctionJump(
        reinterpret_cast<void*>(GetProcAddress(hWinInet, "InternetGetConnectedState")),
        reinterpret_cast<void*>(&Fake_InternetGetConnectedState));
    PatchFunctionJump(
        reinterpret_cast<void*>(GetProcAddress(hWinInet, "InternetGetConnectedStateExW")),
        reinterpret_cast<void*>(&Fake_InternetGetConnectedStateExW));
    PatchFunctionJump(
        reinterpret_cast<void*>(GetProcAddress(hWinInet, "InternetGetConnectedStateExA")),
        reinterpret_cast<void*>(&Fake_InternetGetConnectedStateExA));
}

// 仅在 wininet.dll 尚未加载时运行的一次性初始化线程，打完补丁立刻退出
static DWORD WINAPI InitThread(LPVOID /*lpParam*/) {
    HMODULE hWinInet = LoadLibraryW(L"wininet.dll");
    if (hWinInet) {
        ApplyPatches(hWinInet);
    }
    return 0;
}

BOOL APIENTRY DllMain(HMODULE hModule, DWORD ul_reason_for_call, LPVOID /*lpReserved*/) {
    if (ul_reason_for_call == DLL_PROCESS_ATTACH) {
        DisableThreadLibraryCalls(hModule);
        HMODULE hWinInet = GetModuleHandleW(L"wininet.dll");
        if (hWinInet) {
            ApplyPatches(hWinInet);
        } else {
            HANDLE hThread = CreateThread(nullptr, 0, InitThread, nullptr, 0, nullptr);
            if (hThread) {
                CloseHandle(hThread);
            }
        }
    }
    return TRUE;
}
