const state = { partners: [], batches: [], invoices: [], report: null };

const money = cents => new Intl.NumberFormat("en-US", { style: "currency", currency: "USD", maximumFractionDigits: 0 }).format((cents || 0) / 100);
const date = value => value ? new Date(value).toLocaleDateString("zh-CN", { month: "short", day: "numeric" }) : "--";
const statusLabel = value => ({ draft: "草稿", processing: "处理中", reconciled: "已核销", paid: "已付款", open: "待匹配", matched: "已匹配", disputed: "争议中" }[value] || value);
const initials = name => (name || "--").split(/\s+/).map(part => part[0]).join("").slice(0, 2).toUpperCase();

async function request(path, options) {
  const response = await fetch(path, options);
  const data = await response.json();
  if (!response.ok) throw new Error(data.error || "请求失败");
  return data;
}

async function load() {
  const [report, partners, batches, invoices] = await Promise.all([
    request("/api/dashboard"),
    request("/api/partners"),
    request("/api/batches"),
    request("/api/invoices")
  ]);
  state.report = report;
  state.partners = partners.items || [];
  state.batches = batches.items || [];
  state.invoices = invoices.items || [];
  render();
}

function render() {
  const report = state.report || {};
  document.querySelector("#matched-amount").textContent = money(report.matched_amount);
  document.querySelector("#open-batches").textContent = report.open_batches || 0;
  document.querySelector("#review-items").textContent = report.review_items || 0;
  document.querySelector("#outstanding-amount").textContent = money(report.outstanding_amount);
  document.querySelector("#notice-count").textContent = (report.open_batches || 0) + (report.processing_batches || 0);
  renderExposure(report.partners || []);
  renderBatches(state.batches);
  renderInvoices(state.invoices);
  renderPartnerOptions();
}

function renderExposure(items) {
  const max = Math.max(...items.map(item => item.amount), 1);
  const colors = ["#2d7ff9", "#8563cf", "#1f9d73", "#e68a2e", "#5c91a8"];
  document.querySelector("#exposure-list").innerHTML = items.length ? items.map((item, index) => `
    <div class="exposure-row">
      <span class="exposure-avatar" style="background:${colors[index % colors.length]}">${initials(item.name)}</span>
      <div><div class="exposure-name">${item.name}</div><div class="exposure-meta">${item.currency} · 当前未付</div><div class="exposure-bar"><i style="width:${Math.max(7, item.amount / max * 100)}%"></i></div></div>
      <strong class="exposure-amount">${money(item.amount)}</strong>
    </div>`).join("") : '<div class="loading-row">暂无供应商暴露</div>';
}

function partnerName(id) { return state.partners.find(partner => partner.id === id)?.name || id || "--"; }

function renderBatches(items) {
  document.querySelector("#batch-table").innerHTML = items.length ? items.map(batch => `
    <tr><td><span class="primary-cell">${batch.id.slice(-12)}</span><span class="secondary-cell">${batch.currency} settlement</span></td>
    <td>${partnerName(batch.partner_id)}</td><td>${date(batch.period_start)} – ${date(batch.period_end)}</td>
    <td class="primary-cell">${money(batch.net_amount)}</td><td>${batch.line_count} 条</td>
    <td><span class="status status-${batch.status}">${statusLabel(batch.status)}</span></td><td><button class="row-action" title="查看批次">⋯</button></td></tr>`).join("") : '<tr><td colspan="7" class="loading-cell">暂无结算批次</td></tr>';
}

function renderInvoices(items) {
  document.querySelector("#invoice-table").innerHTML = items.length ? items.map(invoice => `
    <tr><td><span class="primary-cell">${invoice.number || invoice.id.slice(-10)}</span><span class="secondary-cell">${invoice.currency}</span></td>
    <td>${partnerName(invoice.partner_id)}</td><td>${money(invoice.total_amount)}</td><td class="primary-cell">${money(invoice.total_amount - invoice.paid_amount)}</td>
    <td>${date(invoice.due_date)}</td><td><span class="status status-${invoice.status}">${statusLabel(invoice.status)}</span></td><td><button class="row-action" title="查看发票">⋯</button></td></tr>`).join("") : '<tr><td colspan="7" class="loading-cell">暂无发票</td></tr>';
}

function renderPartnerOptions() {
  document.querySelector("#partner-select").innerHTML = state.partners.map(partner => `<option value="${partner.id}">${partner.name}</option>`).join("");
}

async function createBatch(event) {
  event.preventDefault();
  const form = event.currentTarget;
  const start = document.querySelector("#period-start").value;
  const end = document.querySelector("#period-end").value;
  const body = {
    partner_id: document.querySelector("#partner-select").value,
    currency: "USD",
    period_start: `${start}T00:00:00Z`,
    period_end: `${end}T00:00:00Z`,
    lines: [{ shipment_id: `SHP-${Date.now().toString().slice(-6)}`, amount: Number(document.querySelector("#batch-amount").value), fee_amount: 2500, currency: "USD", region: "west" }]
  };
  try {
    await request("/api/batches", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
    form.closest("dialog").close();
    await load();
  } catch (error) {
    alert(error.message);
  }
}

document.querySelector("#refresh-button").addEventListener("click", () => load().catch(error => alert(error.message)));
document.querySelector("#new-batch-button").addEventListener("click", () => {
  const dialog = document.querySelector("#batch-dialog");
  const now = new Date();
  document.querySelector("#period-start").value = new Date(now.getFullYear(), now.getMonth() - 1, 1).toISOString().slice(0, 10);
  document.querySelector("#period-end").value = now.toISOString().slice(0, 10);
  dialog.showModal();
});
document.querySelector("#batch-form").addEventListener("submit", createBatch);
document.querySelector(".dismiss").addEventListener("click", event => event.currentTarget.closest(".notice").remove());
document.querySelector("#export-button").addEventListener("click", () => { window.location.href = "/dashboard-export.json"; });
load().catch(error => { document.querySelectorAll(".loading-cell, .loading-row").forEach(node => node.textContent = error.message); });

