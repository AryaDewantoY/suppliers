let cart = [];
let itemsMap = {};
let isSubmitting = false;

$(function () {

  apiAjax({
    url: 'http://localhost:8080/api/v1/supliers',
    method: 'GET',
    success: res => {
      res.body.forEach(s => {
        $('#supplier').append(
          `<option value="${s.ID}">${s.Name}</option>`
        );
      });
    }
  });

  apiAjax({
    url: 'http://localhost:8080/api/v1/items',
    method: 'GET',
    success: res => {
      res.body.forEach(i => {
        itemsMap[i.ID] = i;
        $('#item').append(
          `<option value="${i.ID}">
            ${i.Name} (Stock: ${i.Stock})
          </option>`
        );
      });
    }
  });

  $('#addItem').on('click', function () {
    const itemId = Number($('#item').val());
    const qty = Number($('#qty').val());

    if (!itemsMap[itemId]) {
      Swal.fire('Error', 'Item tidak valid', 'error');
      return;
    }

    if (qty <= 0) {
      Swal.fire('Invalid Qty', 'Qty harus lebih dari 0', 'warning');
      return;
    }

    const item = itemsMap[itemId];
    const existing = cart.find(c => c.item_id === itemId);
    const totalQty = existing ? existing.qty + qty : qty;

    if (totalQty > item.Stock) {
      Swal.fire('Stock Tidak Cukup', `Stock tersedia: ${item.Stock}`, 'warning');
      return;
    }

    if (existing) {
      existing.qty += qty;
      existing.subtotal = existing.qty * existing.price;
    } else {
      cart.push({
        item_id: item.ID,
        name: item.Name,
        price: item.Price,
        qty: qty,
        subtotal: item.Price * qty
      });
    }

    $('#qty').val('');
    renderCart();
  });

  $('#cart').on('click', '.remove', function () {
    cart.splice($(this).data('i'), 1);
    renderCart();
  });

  $('#submitOrder').on('click', function () {
    if (cart.length === 0 || isSubmitting) return;

    isSubmitting = true;
    renderCart();

    apiAjax({
      url: 'http://localhost:8080/api/v1/purchasing',
      method: 'POST',
      data: JSON.stringify({
        supplier_id: Number($('#supplier').val()),
        items: cart.map(c => ({
          item_id: c.item_id,
          qty: c.qty
        }))
      }),
      success: () => {
        Swal.fire('Success', 'Purchase berhasil', 'success');
        cart = [];
      },
      complete: () => {
        isSubmitting = false;
        renderCart();
      }
    });
  });
});

function renderCart() {
  let total = 0;
  $('#cart tbody').empty();

  cart.forEach((c, i) => {
    total += c.subtotal;
    $('#cart tbody').append(`
      <tr>
        <td>${c.name}</td>
        <td>${c.qty}</td>
        <td>${c.price}</td>
        <td>${c.subtotal}</td>
        <td>
          <button class="btn btn-danger btn-sm remove" data-i="${i}">
            Hapus
          </button>
        </td>
      </tr>
    `);
  });

  $('#grandTotal').text(total.toLocaleString());
  $('#submitOrder').prop('disabled', cart.length === 0 || isSubmitting);
}
