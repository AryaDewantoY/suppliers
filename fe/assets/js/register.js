$('#registerBtn').click(function () {
  const username = $('#username').val().trim();
  const password = $('#password').val();
  const confirmPassword = $('#confirmPassword').val();

  if (!username || !password || !confirmPassword) {
    Swal.fire('Error', 'Semua field wajib diisi', 'warning');
    return;
  }

  if (password !== confirmPassword) {
    Swal.fire('Error', 'Password tidak sama', 'error');
    return;
  }

  $.ajax({
    url: 'http://localhost:8080/api/v1/user/register',
    method: 'POST',
    contentType: 'application/json',
    data: JSON.stringify({
      username: username,
      password: password
    }),
    success: function () {
      Swal.fire({
        title: 'Success',
        text: 'Register berhasil, silakan login',
        icon: 'success'
      }).then(() => {
        window.location.href = 'login.html';
      });
    },
    error: function (xhr) {
      const msg =
        xhr.responseJSON?.message ||
        'Register gagal';

      Swal.fire('Error', msg, 'error');
    }
  });
});
