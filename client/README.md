# کلاینت - فروشگاه کلید-مقدار توزیع‌شده

## معرفی

یک ابزار خط فرمان (CLI) برای ارتباط با فروشگاه کلید-مقدار توزیع‌شده. از هر دو مدل سازگاری نهایی (Eventual) و قوی (Strong) پشتیبانی می‌کند.

## ویژگی‌ها

#### عملیات PUT و GET
#### انتخاب مدل سازگاری به‌صورت جداگانه برای هر درخواست
#### اندازه‌گیری تأخیر (latency) هر درخواست
#### قابلیت ارسال درخواست به هر replica دلخواه

## استفاده

### ساخت

```bash
cd ~/HW3
go build -o client/client ./client
```

### دستور کلی

```bash
./client/client -addr=<URL> -consistency=<مدل> -op=<عملیات> -key=<کلید> [-value=<مقدار>]
```

## پارامترها (Flags)

| پارامتر      | اجباری          | توضیح                                                | مثال                  |
| ------------ | --------------- | ---------------------------------------------------- | --------------------- |
| -addr        | بله             | آدرس replica مقصد                                    | http://localhost:8081 |
| -consistency | خیر             | مدل سازگاری (eventual یا strong) - پیش‌فرض: eventual | eventual              |
| -op          | بله             | نوع عملیات (put یا get)                              | put                   |
| -key         | بله             | نام کلید                                             | x                     |
| -value       | برای PUT اجباری | مقداری که ذخیره می‌شود                               | 10                    |

## مثال‌ها

### عملیات PUT با سازگاری نهایی

```bash
./client/client -addr=http://localhost:8081 -consistency=eventual -op=put -key=x -value=10
```

خروجی:

```text
PUT latency: 8.64ms, success=true, msg=Eventual PUT accepted
```

### عملیات GET با سازگاری نهایی

```bash
./client/client -addr=http://localhost:8082 -consistency=eventual -op=get -key=x
```

خروجی:

```text
GET latency: 2.35ms, key=x, value=10, version=1
```

### عملیات PUT با سازگاری قوی (باید به primary ارسال شود)

```bash
./client/client -addr=http://localhost:8081 -consistency=strong -op=put -key=y -value=20
```

خروجی:

```text
PUT latency: 6.75ms, success=true, msg=Strong PUT committed
```

### عملیات GET با سازگاری قوی (باید به primary ارسال شود)

```bash
./client/client -addr=http://localhost:8081 -consistency=strong -op=get -key=y
```

خروجی:

```text
GET latency: 0.58ms, key=y, value=20, version=1
```

## مدل‌های سازگاری

### نهایی (Eventual)

#### عملیات PUT بلافاصله پاسخ می‌دهد (تکثیر به‌صورت غیرهمزمان انجام می‌شود).
#### عملیات GET ممکن است مقدار قدیمی (stale) برگرداند.
#### می‌توان به هر replica ارسال کرد.

### قوی (Strong)

#### عملیات PUT نیاز به تأیید اکثریت (حداقل ۲ از ۳ replica) دارد.
#### عملیات GET همیشه جدیدترین مقدار را برمی‌گرداند.
#### باید به primary ارسال شود (در غیر این صورت خطا می‌گیرد).

## سناریوهای خطا

### Strong PUT روی secondary (خطا)

```bash
./client/client -addr=http://localhost:8082 -consistency=strong -op=put -key=z -value=30
```

خروجی:

```text
PUT latency: 0.53ms, success=false, msg=
```

(secondary درخواست strong را نمی‌پذیرد)

### Strong PUT با از دست رفتن اکثریت

```bash
./client/client -addr=http://localhost:8081 -consistency=strong -op=put -key=z -value=30
```

خروجی:

```text
PUT latency: 2.90ms, success=false, msg=Majority write failed
```

## سناریوهای آزمایشی

### ۱. مشاهده ناسازگاری موقت

```bash
# نوشتن روی Replica 1
./client/client -addr=http://localhost:8081 -consistency=eventual -op=put -key=x -value=10

# بلافاصله خواندن از Replica 2 
./client/client -addr=http://localhost:8082 -consistency=eventual -op=get -key=x
```

### ۲. تعارض همزمان (Concurrent Conflict)

```bash
./client/client -addr=http://localhost:8081 -consistency=eventual -op=put -key=conflict -value=A &
./client/client -addr=http://localhost:8082 -consistency=eventual -op=put -key=conflict -value=B &
wait
```

### ۳. تأثیر تاخیر شبکه

```bash
# افزودن تأخیر ۵۰۰ میلی‌ثانیه‌ای (نیاز به sudo)
sudo tc qdisc add dev lo root netem delay 500ms

./client/client -addr=http://localhost:8081 -consistency=eventual -op=put -key=delay -value=test

# حذف تأخیر
sudo tc qdisc del dev lo root
```

## متریک‌های نمایش داده شده

| متریک       | توضیح                                                 |
| ----------- | ----------------------------------------------------- |
| PUT latency | مدت زمان تکمیل عملیات PUT (شامل تکثیر در حالت strong) |
| GET latency | مدت زمان تکمیل عملیات GET                             |
| Version     | شماره نسخه فعلی کلید                                  |
| Success     | موفقیت یا شکست عملیات                                 |

## عیب‌یابی

### Connection Refused

#### مطمئن شوید replica مورد نظر روی پورت مشخص شده در حال اجراست.
#### فرمت آدرس را بررسی کنید: http://localhost:8081

### PUT با strong ناموفق

#### مطمئن شوید به primary ارسال می‌کنید.
#### حداقل ۲ replica باید در دسترس باشند.

### مقدار غیرمنتظره

#### در مدل eventual، چند ثانیه صبر کنید تا تکثیر کامل شود.
#### هر ۳ replica را با دستورات جداگانه بررسی کنید.

## وابستگی‌ها

####  گو نسخه ۱٫۱۸ یا بالاتر
#### فقط کتابخانه استاندارد گو

---

