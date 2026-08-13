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
Lane: BE · task T-73 · đọc dòng T-73 trong task.md (grep -n 'T-73' task.md) rồi làm theo §3.


Context (ngữ cảnh) tốt là **nền tảng quan trọng nhất**, nhưng thường là **chưa đủ** để đạt đầu ra xuất sắc.

Bạn có thể hình dung thế này: Context giống như "nguyên liệu và công thức", nhưng bạn vẫn cần hướng dẫn đầu bếp (LLM) cách nấu, dùng dao nào, trình bày ra sao.

Để cải thiện đầu ra vượt qua mức "đã đủ", bạn cần kết hợp context với các kỹ thuật sau:

### 1. Phân tách nhiệm vụ (Decomposition)
LLM xử lý thông tin tuần tự, càng ít phải làm cùng lúc, kết quả càng tốt. Đừng đưa một context khổng lồ và hỏi một câu phức tạp.

- **Thay vì:** "Dựa vào báo cáo tài chính 50 trang này, hãy phân tích điểm yếu, viết email cho CEO, rồi tạo slide tóm tắt."
- **Hãy tách nhỏ:**
    1.  "Trích xuất 3 điểm yếu chính trong báo cáo này."
    2.  "Dùng 3 điểm yếu đó, soạn email cho CEO."
    3.  "Chuyển email đó thành 3 gạch đầu dòng để bỏ vào slide."

### 2. Định dạng đầu ra cụ thể
Context có thể mơ hồ về cấu trúc mong muốn. Hãy áp đặt cấu trúc để "gọt" đầu ra.

- **Thay vì:** "Viết đánh giá sản phẩm" (dù context có đầy đủ tính năng).
- **Hãy dùng template:**
  ```
  Viết đánh giá với cấu trúc sau:
  Tiêu đề: [Tiêu đề hấp dẫn]
  Tóm tắt: [Mô tả trong 1 câu]
  Ưu điểm:
  - [Ưu điểm 1]
  - [Ưu điểm 2]
  Nhược điểm:
  - [Nhược điểm 1]
  Kết luận: [Ai nên mua sản phẩm này]
  ```

### 3. Phân vai và đối tượng mục tiêu
Context thường thiếu thông tin về "ai đang viết" và "viết cho ai". Đây là yếu tố thay đổi hoàn toàn giọng văn và cách chọn lọc thông tin.

- **Phân vai:** *"Bạn là một kiến trúc sư giải pháp cloud dày dạn kinh nghiệm, người ưa thích sự chính xác."*
- **Đối tượng mục tiêu:** *"Giải thích khái niệm này cho một sinh viên năm nhất"* hoặc *"Viết email bán hàng này cho giám đốc tài chính (CFO)"*.

### 4. Kỹ thuật "Dây xích suy nghĩ" (Chain-of-Thought)
Đây là vũ khí bí mật khi context đã tốt mà LLM vẫn trả lời sai hoặc hời hợt. Bạn bắt LLM phải "nghĩ" thành tiếng.

- **Prompt:** "Hãy đọc bối cảnh sau. Trước khi trả lời, hãy làm từng bước:
    1. Xác định các giả định chính trong bài toán.
    2. Phác thảo 2-3 hướng giải quyết khả thi.
    3. Chọn hướng tốt nhất và giải thích lý do.
    Sau đó, hãy đưa ra câu trả lời cuối cùng."

### 5. Cung cấp Ví dụ (Few-Shot Prompting)
Context cho biết *cái gì*, còn ví dụ cho biết *như thế nào*. LLM bắt chước rất giỏi.

- Đưa ra 1-3 cặp "Input-Output" mẫu trong chính prompt của bạn.
- **Ví dụ:** Bạn muốn trích xuất cảm xúc từ đánh giá, hãy đưa ra mẫu:
    - *Input: "Sản phẩm dùng tạm được." | Output: Trung tính*
    - *Input: "Quá tệ, phí tiền!" | Output: Tiêu cực*
    - *Input: "Mình rất hài lòng." | Output: Tích cực*
    - *Input: "Đóng gói cẩn thận." | Output: ?*

### 6. Các tham số điều khiển (Với người dùng kỹ thuật)
Nếu bạn đang dùng API, context tốt cần đi kèm tham số phù hợp:

- **Nhiệt độ (Temperature):** Hạ thấp (0.1-0.3) cho phân tích, trích xuất dữ kiện. Tăng cao (0.7-0.9) cho sáng tạo. Dùng context với nhiệt độ cao dễ bị "bịa" ra khỏi khung.
- **Top P:** Kết hợp với Temperature để kiểm soát độ đa dạng.

### Tóm lại:
**Context tốt trả lời câu hỏi "Về cái gì?".** Nhưng để đạt đầu ra xuất sắc, bạn cần trả lời thêm:
- **"Ai làm?"** (Vai trò)
- **"Cho ai?"** (Đối tượng)
- **"Làm từng bước thế nào?"** (Chuỗi suy nghĩ, Phân tách)
- **"Thành quả trông ra sao?"** (Định dạng, Ví dụ)

Ví dụ so sánh: **Context "đủ"** và **Prompt "xuất sắc"**

**Context:** "Công ty A lợi nhuận giảm 20% do chuỗi cung ứng đứt gãy. Sản phẩm chính là điện thoại X, ra mắt năm ngoái, vòng đời sắp hết. Đối thủ B vừa ra sản phẩm cạnh tranh."

**Prompt chỉ dùng Context:** "Phân tích công ty A."
*(Kết quả: Một bài phân tích lan man, có thể thiếu chiều sâu.)*

**Prompt kết hợp kỹ thuật:** "Vai trò: Nhà phân tích chiến lược cấp cao. Đối tượng: CEO. Nhiệm vụ: Dựa vào bối cảnh [Context], hãy làm theo 2 bước: 1. Chỉ ra **đúng 2** rủi ro chết người. 2. Với mỗi rủi ro, đề xuất **1** hành động chiến lược cụ thể cho quý tới. Trình bày dưới dạng báo cáo 1 trang."
*(Kết quả: Súc tích, có cấu trúc, hướng hành động, đúng giọng điệu cho CEO.)*

Lần tới khi viết prompt, hãy tự hỏi: *"Ngoài việc đưa thông tin vào, mình đã hướng dẫn nó cách tư duy và định dạng đầu ra chưa?"*

1. Phân vai (ai đang viết) quyết định điều gì?
Nó kiểm soát chuyên môn, thái độ và quyền hạn trong câu trả lời.
2. Đối tượng mục tiêu (viết cho ai) quyết định điều gì?
Nó kiểm soát độ phức tạp, ví dụ sử dụng, và cả những gì nên giữ lại / lược bỏ.
1. Phân tách nhiệm vụ (Decomposition)
LLM xử lý thông tin tuần tự, càng ít phải làm cùng lúc, kết quả càng tốt. Đừng đưa một context khổng lồ và hỏi một câu phức tạp.
2. Định dạng đầu ra cụ thể
Context có thể mơ hồ về cấu trúc mong muốn. Hãy áp đặt cấu trúc để "gọt" đầu ra.
3. Phân vai và đối tượng mục tiêu
Context thường thiếu thông tin về "ai đang viết" và "viết cho ai". Đây là yếu tố thay đổi hoàn toàn giọng văn và cách chọn lọc thông tin.
4. Kỹ thuật "Dây xích suy nghĩ" (Chain-of-Thought)
Đây là vũ khí bí mật khi context đã tốt mà LLM vẫn trả lời sai hoặc hời hợt. Bạn bắt LLM phải "nghĩ" thành tiếng.

Prompt: "Hãy đọc bối cảnh sau. Trước khi trả lời, hãy làm từng bước:

Xác định các giả định chính trong bài toán.
Phác thảo 2-3 hướng giải quyết khả thi.
Chọn hướng tốt nhất và giải thích lý do.
Sau đó, hãy đưa ra câu trả lời cuối cùng."
5. Cung cấp Ví dụ (Few-Shot Prompting)