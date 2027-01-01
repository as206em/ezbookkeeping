(function () {
    'use strict';

    var storageKey = 'ebk_expense_view_key';

    function byId(id) {
        return document.getElementById(id);
    }

    // the key arrives in the url fragment, which browsers never send to the server
    function getKey() {
        var fromUrl = window.location.hash.slice(1);

        if (fromUrl) {
            window.localStorage.setItem(storageKey, fromUrl);
            window.history.replaceState(null, '', window.location.pathname);
        }

        return window.localStorage.getItem(storageKey);
    }

    function monthName(yearMonth) {
        var parts = yearMonth.split('-');
        return new Date(Number(parts[0]), Number(parts[1]) - 1, 1).toLocaleDateString('en-US', { month: 'long' });
    }

    function showStatus(text) {
        byId('status').textContent = text;
        byId('status').hidden = false;
        byId('content').hidden = true;
    }

    function fillBar(fill, spent, budget) {
        fill.style.width = Math.max(0, Math.min(100, spent / budget * 100)) + '%';
        fill.className = spent > budget ? 'full' : '';
    }

    function render(data) {
        var format = new Intl.NumberFormat('en-US', { style: 'currency', currency: data.currency, maximumFractionDigits: 0, minimumFractionDigits: 0 });
        var money = function (cents) {
            return format.format(cents / 100);
        };
        var leftOrOver = function (spent, budget) {
            return spent > budget ? money(spent - budget) + ' over ' + money(budget) : money(budget - spent) + ' left of ' + money(budget);
        };

        byId('title').textContent = 'Spent in ' + monthName(data.month);
        byId('total').textContent = money(data.total);
        byId('previous').textContent = monthName(data.previousMonth) + ': ' + money(data.previousTotal);
        byId('incomplete').hidden = !data.incomplete;
        byId('budget').hidden = !data.budgetTotal;

        if (data.budgetTotal) {
            fillBar(byId('budget-fill'), data.budgetedSpent, data.budgetTotal);
            byId('budget-text').textContent = leftOrOver(data.budgetedSpent, data.budgetTotal) + ' budgets';
            byId('budget-text').className = data.budgetedSpent > data.budgetTotal ? 'over' : '';
            byId('unbudgeted').textContent = data.unbudgetedSpent ? 'Plus ' + money(data.unbudgetedSpent) + ' in categories with no budget' : '';
        }

        byId('categories').replaceChildren.apply(byId('categories'), data.categories.map(function (category) {
            var item = document.createElement('li');
            var row = document.createElement('div');
            var name = document.createElement('span');
            var note = document.createElement('span');

            row.className = 'row';
            name.textContent = category.name;
            note.textContent = category.budget ? leftOrOver(category.spent, category.budget) : money(category.spent) + ' spent, no budget';
            note.className = category.budget && category.spent > category.budget ? 'over' : '';
            row.append(name, note);
            item.append(row);

            if (category.budget) {
                var bar = document.createElement('div');
                var fill = document.createElement('div');

                bar.className = 'bar';
                fillBar(fill, category.spent, category.budget);
                bar.append(fill);
                item.append(bar);
            }

            return item;
        }));

        byId('status').hidden = true;
        byId('content').hidden = false;
    }

    function load() {
        var key = getKey();

        if (!key) {
            showStatus('Open the link you were sent to see the expenses.');
            return;
        }

        fetch('api/v1/expense-view/summary.json', { headers: { 'X-View-Key': key }, cache: 'no-store' }).then(function (response) {
            if (response.status === 401 || response.status === 404) {
                showStatus('This link no longer works. Ask for a new one.');
                return null;
            }

            return response.json().then(function (body) {
                if (!body.success) {
                    throw new Error(body.errorMessage);
                }

                render(body.result);
            });
        }).catch(function () {
            showStatus('Could not load the expenses. Check the connection and reopen.');
        });
    }

    // refresh when the app comes back to the foreground
    document.addEventListener('visibilitychange', function () {
        if (document.visibilityState === 'visible') {
            load();
        }
    });
    window.addEventListener('hashchange', load);
    load();
})();
