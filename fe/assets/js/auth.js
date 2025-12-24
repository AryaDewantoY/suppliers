$('#loginBtn').click(function () {
  $.ajax({
    url: 'http://localhost:8080/api/v1/user/login',
    method: 'POST',
    contentType: 'application/json',
    data: JSON.stringify({
      username: $('#username').val(),
      password: $('#password').val()
    }),
    success: function (res) {
      console.log('LOGIN RESPONSE:', res);

      const bearerToken = res?.body?.token;

      if (!bearerToken) {
        Swal.fire('Error', 'Token tidak ditemukan', 'error');
        return;
      }

      const pureToken = bearerToken.replace('Bearer ', '');

      localStorage.setItem('token', pureToken);

      console.log('Token tersimpan:', pureToken);

      window.location.href = 'dashboard.html';
    },
    error: function () {
      Swal.fire('Login Failed', 'Username / Password salah', 'error');
    }
  });
});