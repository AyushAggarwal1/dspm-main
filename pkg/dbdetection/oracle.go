package dbdetection

import (
	"os"
	"os/exec"
)

func DetectOracleInstallation() bool {
    // Check for Oracle Home directory
    oracleHomeDirs := []string{"/opt/oracle", "/u01/app/oracle", "/home/oracle"}
    for _, dir := range oracleHomeDirs {
        if _, err := os.Stat(dir); err == nil {
            return true
        }
    }

    // Check for Oracle processes
    oracleProcesses := []string{"oracle", "tnslsnr", "sqlplus", "oraclestart"}
    for _, process := range oracleProcesses {
        cmd := exec.Command("pgrep", process)
        if err := cmd.Run(); err == nil {
            return true
        }
    }

    // Check for Oracle environment variables
    oracleEnvVars := []string{"ORACLE_HOME", "ORACLE_SID", "TNS_ADMIN"}
    for _, envVar := range oracleEnvVars {
        if os.Getenv(envVar) != "" {
            return true
        }
    }

    // Check for Oracle Inventory directory (on Unix-like systems)
    if _, err := os.Stat("/etc/oracle-release"); err == nil {
        return true
    }

    // Add more checks as needed

    // If none of the checks succeed, return false
    return false
}