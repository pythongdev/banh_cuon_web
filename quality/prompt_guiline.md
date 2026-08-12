Prompt tốt = 5 vế, context chỉ là 1
Vế	Câu hỏi nó trả lời	Hỏng thì ra gì
Nhiệm vụ	Làm một việc gì, động từ cụ thể	Model làm 3 việc nửa vời, hoặc làm việc bên cạnh
Ngữ cảnh	Cần biết gì mới làm đúng	Bịa ra chi tiết thiếu, rất tự tin
Ràng buộc	Cấm chạm gì, phải giữ gì	"Tiện tay" sửa file ngoài phạm vi
Biên nhận	Lệnh nào chứng minh nó xong	"Đã viết code" thay cho "đã chạy"
Hình dạng đầu ra	Dài bao nhiêu, định dạng gì, cho ai đọc	Đúng nội dung, sai kích cỡ, phải làm lại
CLAUDE.md của bạn đã mã hoá đúng 5 vế này rồi: §1 là nhiệm vụ + ngữ cảnh (lane + gói nạp), §2.4 và §3-TỰ RÀ là ràng buộc, §3-KIỂM CHỨNG + §4 là biên nhận. Đó là lý do nó hoạt động — nó không phải "file context", nó là khuôn prompt.

Ba thứ context không bao giờ cứu được
Kích cỡ sai. Task quá to thì thêm context chỉ làm nó trôi có căn cứ hơn. §9 của bạn xử lý cái này: 1 lane · ≤3 file · 1 biên nhận. Vượt ⇒ chẻ trước khi làm, không phải cố nạp thêm.

Thứ tự ưu tiên khi có xung đột. Context nói A và B đều đúng; prompt phải nói cái nào thắng. §2 của bạn làm đúng việc này bằng cột "Ai thắng khi lệch" — code thắng tài liệu, quality/ thắng step.md. Không có dòng đó thì mỗi session tự phân xử một kiểu.

Điểm lùi. Prompt không nói "commit trước khi sửa" thì context nào cũng không ngăn được một diff 40 file không ai rà. §11.

Bẫy ngược: context nhiều ≠ context tốt
Đây là chỗ hay bị hiểu sai nhất. Nạp thừa làm loãng chú ý — tín hiệu quan trọng bị chôn giữa 1.300 dòng nền. §1.3 và §12 của bạn chống đúng cái này (step.md chỉ đọc đúng mục, CLAUDE.md ≤175 dòng, mỗi dòng ≤400 byte để grep thay được Read).

Thước đo thực tế: mỗi dòng context bạn nạp phải thay đổi được một quyết định trong session này. Không thay đổi quyết định nào ⇒ nó là nhiễu, dù nó đúng.

Kiểm tra nhanh một prompt trước khi gửi
Nếu tôi đưa prompt này cho người khác, họ có làm ra cùng một thứ không? Không ⇒ thiếu ràng buộc, không phải thiếu context.
Câu nào trong prompt cho tôi biết khi nào được dừng? Không có ⇒ thêm biên nhận.
Vế nào có thể hiểu theo hai nghĩa mà hai nghĩa dẫn tới hai việc khác nhau? Có ⇒ chốt, hoặc nói rõ giả định.
Tôi đã nạp file nào mà không dùng tới? Có ⇒ bỏ ra lần sau.
Điểm yếu thực tế của prompt trong repo này không nằm ở context — nó khá đầy đủ. Nó nằm ở chỗ prompt của bạn khi mở session thường không khai biên nhận, nên §3-KIỂM CHỨNG phải tự suy ra từ bảng lane. Khai thẳng một dòng như mẫu ở §1 sẽ cắt được phần lớn sai lệch còn lại.