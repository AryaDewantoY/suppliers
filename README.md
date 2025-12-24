Step Menjalankan project Test Supplier.

Di sini saya sudah membuat data faker seeder dan migration automatis yang perlu di buka tanda komen'nya di main.go pada 
"// Run Migrations and Seeders Open Command if needed
	// seeder.RunSeeder(gdb)
	// migrations.Migrate(gdb)"
jika sudah melakukan go run main.go maka bisa di komen lagi, khawatir jika di run ulang akan terjadi migrasi automatis.

Kalau ingin FK benar-benar enforce di DB, tambahkan setelah migrate dan bisa buka command nya yg ada di migrate.go itu bisa di buka komennya pada db.exec, (ini bersifat opsional).

jika dari liveserver, jangan lupa posisi cd-fe supaya langsung ke pages login

WEBHOOK_URL="https://webhook.site/9abf5367-2f37-49cd-a3e6-8ec4e2577b16"
ini untuk url web hook.

semua sudah saya kerjakan sesuai requierment, semoga ada hasil dari test ini.
Terima Kasih

Regards,
Arya Dewanto