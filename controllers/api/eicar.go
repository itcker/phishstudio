package api

import (
	"net/http"
)

// EICARTestFile 下载 EICAR 标准测试文件（防护通道检验）。
//
// EICAR 是反病毒行业约定的无害测试样本：68 字节的标准字符串，任何杀毒软件
// 都会按病毒处理它，但它本身不含任何可执行逻辑。用途：把该文件作为附件经
// 发信通道投递（建议发到 IT 自有测试邮箱），检验邮件网关 / 终端杀软是否
// 真的在拦截——通道有效则邮件被网关退信或隔离，通道失效则文件完整落地。
// 检验结果与员工行为无关，属「测机器」的独立演练类目。
func (as *Server) EICARTestFile(w http.ResponseWriter, r *http.Request) {
	RecordAudit(r, "generate", "eicar", "EICAR 测试文件", "下载 EICAR 标准防护测试文件（无害样本）")
	const eicar = "X5O!P%@AP[4\\PZX54(P^)7CC)7}$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*"
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="eicar_test.txt"`)
	w.Write([]byte(eicar))
}
