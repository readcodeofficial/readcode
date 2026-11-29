package payroll;

/** Factories for the task bodies the batch runs. They only talk to the audit log and fakes passed in. */
public final class PayrollTasks {

    public interface BankGateway {
        /** Moves money; throws if the bank refuses the transfer. */
        void transfer(String employeeId, long cents) throws Exception;
    }

    public interface Ledger {
        int openEntries();

        void markReconciled();
    }

    private PayrollTasks() {
    }

    public static PayrollJob.Task payslip(AuditLog audit, String employeeId, long grossCents, int taxBasisPoints) {
        return () -> {
            audit.record("computing payslip for " + employeeId);
            if (grossCents <= 0) {
                throw new IllegalArgumentException("gross pay must be positive for " + employeeId);
            }
            long tax = grossCents * taxBasisPoints / 10_000;
            long net = grossCents - tax;
            audit.record("net pay for " + employeeId + " = " + net);
            return net;
        };
    }

    public static PayrollJob.Task payout(AuditLog audit, BankGateway bank, String employeeId, long cents) {
        return () -> {
            audit.record("transferring " + cents + " to " + employeeId);
            bank.transfer(employeeId, cents);
            audit.record("transfer confirmed for " + employeeId);
            return cents;
        };
    }

    public static PayrollJob.Task reconcile(AuditLog audit, Ledger ledger) {
        return () -> {
            int open = ledger.openEntries();
            audit.record("reconciling " + open + " open ledger entries");
            ledger.markReconciled();
            return open;
        };
    }
}
