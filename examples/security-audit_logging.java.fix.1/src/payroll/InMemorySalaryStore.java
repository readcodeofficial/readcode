package payroll;

import java.util.HashMap;
import java.util.Map;
import java.util.Optional;

public class InMemorySalaryStore {

    private final Map<String, Long> salaries = new HashMap<>();
    private boolean down;

    public InMemorySalaryStore with(String employeeId, long salaryCents) {
        salaries.put(employeeId, salaryCents);
        return this;
    }

    public void setDown(boolean down) {
        this.down = down;
    }

    public Optional<Long> salary(String employeeId) {
        return Optional.ofNullable(salaries.get(employeeId));
    }

    public void update(String employeeId, long salaryCents) {
        if (down) {
            throw new IllegalStateException("payroll store unavailable");
        }
        salaries.put(employeeId, salaryCents);
    }
}
